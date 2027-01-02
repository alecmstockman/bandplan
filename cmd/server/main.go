package main

import (
	"bandplan/internal/accountverification"
	"bandplan/internal/admin"
	"bandplan/internal/analytics"
	"bandplan/internal/auth"
	"bandplan/internal/bands"
	"bandplan/internal/calendar"
	"bandplan/internal/chats"
	"bandplan/internal/checklists"
	"bandplan/internal/database"
	"bandplan/internal/events"
	"bandplan/internal/files"
	"bandplan/internal/goals"
	"bandplan/internal/health"
	"bandplan/internal/help"
	"bandplan/internal/home"
	"bandplan/internal/images"
	"bandplan/internal/members"
	"bandplan/internal/middleware"
	"bandplan/internal/notifications"
	"bandplan/internal/pages"
	"bandplan/internal/profile"
	"bandplan/internal/realtime"
	"bandplan/internal/registration"
	"bandplan/internal/reminders"
	"bandplan/internal/setlists"
	"bandplan/internal/settings"
	"bandplan/internal/songs"
	"bandplan/internal/storage"
	"bandplan/internal/templates"
	"bandplan/internal/todos"
	"bandplan/internal/websocket"
	"context"
	"encoding/hex"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/gorilla/csrf"
)

var messages []string

func authenticatedRoutes(service *auth.Service, require func(*auth.Service, http.Handler) http.Handler) func(*http.ServeMux, string, http.HandlerFunc) {
	return func(mux *http.ServeMux, pattern string, handler http.HandlerFunc) {
		mux.Handle(
			pattern,
			middleware.RequestID(
				middleware.MiddlewareRecover(
					middleware.ClientIP(
						require(service, middleware.RequestLogging(handler)),
					),
				),
			),
		)
	}
}

func handleLimited(mux *http.ServeMux, pattern string, handler http.HandlerFunc, limiter *middleware.Limiter) {
	mux.Handle(
		pattern,
		middleware.RequestID(
			middleware.MiddlewareRecover(
				middleware.ClientIP(
					middleware.RequestLogging(
						limiter.Middleware(
							handler,
						),
					),
				),
			),
		),
	)
}

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		ReplaceAttr: func(groups []string, attr slog.Attr) slog.Attr {
			if len(groups) == 0 && attr.Key == slog.MessageKey {
				attr.Key = "message"
			}
			return attr
		},
	})))

	slog.Info("server starting")

	if err := analytics.Init(); err != nil {
		slog.Warn("unable to initialize PostHog client", "error", err)
	}
	// PostHog error tracking from this one place.
	slog.SetDefault(slog.New(analytics.WrapSlogHandler(slog.Default().Handler(), func(ctx context.Context) string {
		if authContext, err := auth.FromContext(ctx); err == nil && authContext.User.UserID != "" {
			return authContext.User.UserID
		}
		return "bandplan-server"
	})))
	defer func() {
		if err := analytics.Close(); err != nil {
			slog.Warn("error closing PostHog client", "error", err)
		}
	}()

	db := database.ConnectDB()
	defer db.Close()

	slog.Info("database connection successful")

	tmpl := templates.Parse()

	r2Storage, err := storage.NewR2Storage(context.Background())
	if err != nil {
		slog.Error("unable to initialize R2 storage", "error", err)
		os.Exit(1)
	}

	notificationStore := notifications.NewStore(db)
	hub := realtime.NewHub(realtime.NewStore(db), notificationStore)
	go hub.Run()

	regLimiter := middleware.NewRegistrationLimiter()
	loginLimiter := middleware.NewLoginLimiter()
	loginEmailLimiter := middleware.NewLoginEmailLimiter()
	verificationEmailLimiter := middleware.NewVerificationEmailLimiter()
	verificationService := accountverification.NewService(accountverification.NewStore(db))

	authStore := auth.NewStore(db)
	authService := auth.NewService(loginEmailLimiter, authStore)
	handleAuth := authenticatedRoutes(authService, middleware.RequireAuth)
	handleUser := authenticatedRoutes(authService, middleware.RequireUser)

	imageService := images.NewService(r2Storage)
	profileService := profile.NewService(profile.NewStore(db), imageService, verificationService)
	profileHandler := profile.NewHandler(tmpl, profileService)

	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	mux := http.NewServeMux()

	fs := http.FileServer(http.Dir("./static"))
	mux.Handle("/static/", http.StripPrefix("/static/", fs))

	healthHandler := &health.Handler{}
	mux.HandleFunc("GET /health", healthHandler.Check)

	key, err := hex.DecodeString(os.Getenv("CSRF_AUTH_KEY"))
	if err != nil || len(key) != 32 {
		slog.Error("CSRF_AUTH_KEY must contain 64 hexadecimal characters")
		os.Exit(1)
	}

	appEnv := strings.ToLower(strings.TrimSpace(os.Getenv("APP_ENV")))
	railwayDeployment := os.Getenv("RAILWAY_ENVIRONMENT_ID") != ""

	if appEnv != "development" && appEnv != "production" {
		slog.Error("APP_ENV must be development or production")
		os.Exit(1)
	}

	csrfSecure, err := strconv.ParseBool(os.Getenv("CSRF_SECURE"))
	if err != nil {
		slog.Error("CSRF_SECURE must be true or false")
		os.Exit(1)
	}

	if (appEnv == "production" || railwayDeployment) && !csrfSecure {
		slog.Error("secure cookies are required in production")
		os.Exit(1)
	}

	csrfProtection := csrf.Protect(
		key,
		csrf.Path("/"),
		csrf.ErrorHandler(middleware.CSRFErrorHandler(mux)),
		csrf.Secure(csrfSecure),
		csrf.HttpOnly(true),
		csrf.SameSite(csrf.SameSiteLaxMode),
	)

	protectedHandler := csrfProtection(
		middleware.CSRFTokenCookie(mux, csrfSecure),
	)
	protectedHandler = middleware.LimitChecklistForms(protectedHandler)
	if !csrfSecure {
		protectedHandler = middleware.CSRFPlaintext(protectedHandler)
	}

	mux.HandleFunc("GET /service-worker.js", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-cache")
		http.ServeFile(w, r, "./static/service-worker.js")
	})
	notificationService := notifications.NewService(hub.PushPresence, notificationStore)
	notificationHandler := notifications.NewHandler(tmpl, notificationService)
	handleAuth(mux, "POST /push/subscription", notificationHandler.PushSubscription)

	remindersStore := reminders.NewStore(db)
	remindersService := reminders.NewService(remindersStore, hub, notificationService)
	go remindersService.Run(ctx)

	publicPages := pages.NewHandler(tmpl)
	mux.HandleFunc("GET  /terms", publicPages.Terms)
	mux.HandleFunc("GET  /privacy", publicPages.Privacy)
	mux.HandleFunc("GET  /install", publicPages.Install)

	authHandler := auth.NewHandler(tmpl, authService, csrfSecure)
	mux.HandleFunc("GET  /password/reset", authHandler.PasswordResetRequestPage)
	mux.HandleFunc("POST /password/reset", authHandler.PasswordResetRequest)
	mux.HandleFunc("GET /password/reset/update", authHandler.PasswordResetPage)
	mux.HandleFunc("POST /password/reset/update", authHandler.PasswordReset)

	homeService := home.NewService(home.NewStore(db))
	homeHandler := home.NewHandler(tmpl, homeService)

	handleAuth(mux, "GET /{$}", homeHandler.Page)
	handleAuth(mux, "GET /home", homeHandler.Page)

	registrationService := registration.NewService(registration.NewStore(db))
	registrationHandler := registration.NewHandler(tmpl, registrationService, verificationService, csrfSecure)
	mux.HandleFunc("GET /register/1", registrationHandler.AccessCodePage)
	handleLimited(mux, "POST /register/1", registrationHandler.AccessCodePage, regLimiter)
	mux.HandleFunc("GET  /register/2", registrationHandler.UserInfoPage)
	handleLimited(mux, "POST /register/2", registrationHandler.UserInfoPage, regLimiter)
	handleLimited(mux, "POST /register/2-submit", registrationHandler.UserInfoSubmit, regLimiter)
	handleLimited(mux, "GET  /register/3", registrationHandler.BandPage, regLimiter)
	handleLimited(mux, "POST /register/3", registrationHandler.BandPage, regLimiter)
	handleLimited(mux, "POST /register/3-submit", registrationHandler.BandSubmit, regLimiter)
	handleLimited(mux, "POST /register/4", registrationHandler.PasswordSubmit, regLimiter)

	mux.HandleFunc("GET  /register/5", registrationHandler.EmailPage)

	verificationHandler := accountverification.NewHandler(tmpl, verificationService)
	mux.HandleFunc("GET  /email/verification/page", verificationHandler.Page)
	mux.HandleFunc("POST /email/verification", verificationHandler.Verify)
	mux.HandleFunc("GET /email/verification/resend", verificationHandler.ResendPage)
	handleLimited(mux, "POST /email/verification/resend", verificationHandler.Resend, verificationEmailLimiter)
	bandsService := bands.NewService(bands.NewStore(db), imageService)
	bandsHandler := bands.NewHandler(tmpl, bandsService, authService)
	mux.HandleFunc("GET  /band/email/verification/page", bandsHandler.EmailVerificationPage)
	mux.HandleFunc("POST /band/email/verification", bandsHandler.EmailVerification)

	mux.HandleFunc("GET   /login", authHandler.LoginPage)
	handleLimited(mux, "POST  /login/enter", authHandler.Login, loginLimiter)
	mux.HandleFunc("POST /logout", authHandler.Logout)

	websocketService := websocket.NewService(websocket.NewStore(db), hub, notificationService.SendPushToUserWithContent)
	websocketHandler := websocket.NewHandler(websocketService)
	handleAuth(mux, "GET /ws/chat", websocketHandler.Chat)

	chatsService := chats.NewService(chats.NewStore(db), imageService)
	chatsHandler := chats.NewHandler(tmpl, chatsService)

	handleAuth(mux, "GET  /chats", chatsHandler.ChatsPage)
	handleAuth(mux, "GET  /chats/add", chatsHandler.CreatePage)
	handleAuth(mux, "POST /chats/members/select", chatsHandler.MemberSelect)
	handleAuth(mux, "POST /chats/members/remove", chatsHandler.MemberRemove)
	handleAuth(mux, "POST /chats/create", chatsHandler.Create)
	handleAuth(mux, "GET  /chat", chatsHandler.Page)
	handleAuth(mux, "GET  /chat/settings", chatsHandler.Settings)
	handleAuth(mux, "GET  /chat/settings/members", chatsHandler.MemberSettings)
	handleAuth(mux, "GET  /chat/settings/pinned-chats", chatsHandler.PinnedMessages)
	handleAuth(mux, "POST /chat/leave", chatsHandler.Leave)
	handleAuth(mux, "POST /chat/delete", chatsHandler.Delete)
	handleAuth(mux, "GET  /chat/image", chatsHandler.ImageAddPage)
	handleAuth(mux, "POST /chat/image/save", chatsHandler.ImageSave)
	handleAuth(mux, "POST /chat/temp-art/add", chatsHandler.TempArtUpload)
	handleAuth(mux, "DELETE /chat/temp-art/delete", chatsHandler.TempArtReset)
	handleAuth(mux, "POST /chat/message/reaction", chatsHandler.MessageReaction)
	handleAuth(mux, "GET  /chat/message/edit", chatsHandler.MessageEdit)
	handleAuth(mux, "POST /chat/message/pin", chatsHandler.MessagePin)
	handleAuth(mux, "POST /chat/message/pin/remove", chatsHandler.MessageUnpin)
	handleAuth(mux, "POST /chat/message/delete", chatsHandler.MessageDelete)

	filesStore := files.NewStore(db)
	filesService := files.NewService(r2Storage, filesStore)
	filesHandler := files.NewHandler(tmpl, filesService)

	songsService := songs.NewService(songs.NewStore(db), r2Storage, imageService, notificationService)
	songsHandler := songs.NewHandler(tmpl, imageService, filesService, songsService)
	handleAuth(mux, "GET  /songs", songsHandler.SongsPage)
	handleAuth(mux, "GET  /song/create", songsHandler.Create)
	handleAuth(mux, "POST /songs/temp-art/add", songsHandler.SongTempArt)
	handleAuth(mux, "DELETE /songs/temp-art/delete", songsHandler.SongTempArtDelete)
	handleAuth(mux, "POST /song/save", songsHandler.Save)
	handleAuth(mux, "GET  /songs/search", songsHandler.Search)
	handleAuth(mux, "GET  /songs/itunes/query", songsHandler.ITunesQueryPage)
	handleAuth(mux, "GET  /songs/itunes/download", songsHandler.ITunesQuery)
	handleAuth(mux, "GET  /songs/itunes/results", songsHandler.ITunesResults)
	handleAuth(mux, "POST /songs/itunes/create", songsHandler.ITunesAddSong)
	handleAuth(mux, "GET  /song", songsHandler.Page)
	handleAuth(mux, "GET  /song/edit", songsHandler.Edit)
	handleAuth(mux, "POST /song/update", songsHandler.Update)
	handleAuth(mux, "POST /songs/song/delete", songsHandler.Delete)
	handleAuth(mux, "GET  /song/lyrics", songsHandler.Lyrics)
	handleAuth(mux, "GET  /song/description", songsHandler.Description)
	handleAuth(mux, "GET  /song/notes", songsHandler.Notes)
	handleAuth(mux, "GET  /song/text/edit", songsHandler.TextEdit)
	handleAuth(mux, "POST /song/text/update", songsHandler.TextUpdate)
	handleAuth(mux, "GET  /song/chart", songsHandler.ChartPage)
	handleAuth(mux, "POST /song/chart/upload", songsHandler.ChartUpload)
	handleAuth(mux, "POST /song/chart/delete", songsHandler.ChartDelete)

	setlistsService := setlists.NewService(setlists.NewStore(db), notificationService, imageService, hub)
	setlistsHandler := setlists.NewHandler(tmpl, setlistsService)
	handleAuth(mux, "GET  /setlists", setlistsHandler.SetlistsPage)
	handleAuth(mux, "GET  /setlists/add", setlistsHandler.SetlistsAdd)
	handleAuth(mux, "POST /setlists/temp-art/add", setlistsHandler.SetlistTempArt)
	handleAuth(mux, "DELETE /setlists/temp-art/delete", setlistsHandler.SetlistTempArtDelete)
	handleAuth(mux, "POST /setlists/create", setlistsHandler.Create)
	handleAuth(mux, "POST /setlists/delete", setlistsHandler.Delete)
	handleAuth(mux, "GET  /setlist", setlistsHandler.Page)
	handleAuth(mux, "GET  /setlist/info", setlistsHandler.Info)
	handleAuth(mux, "GET  /setlist/info/notes/edit", setlistsHandler.InfoNotesEdit)
	handleAuth(mux, "POST /setlist/info/notes/save", setlistsHandler.InfoNotesSave)
	handleAuth(mux, "POST /setlist/add", setlistsHandler.SongAdd)
	handleAuth(mux, "GET  /setlist/edit", setlistsHandler.Edit)
	handleAuth(mux, "POST /setlist/update", setlistsHandler.Update)
	handleAuth(mux, "POST /setlist/delete", setlistsHandler.RemoveSong)
	handleAuth(mux, "POST /setlist/transition/delete", setlistsHandler.RemoveTransition)

	handleAuth(mux, "GET /setlist/add/songs", setlistsHandler.SongsAddPage)
	handleAuth(mux, "POST /setlist/add/songs/save", setlistsHandler.SongsAdd)

	handleAuth(mux, "GET  /setlist/songs", setlistsHandler.SetlistSongs)
	handleAuth(mux, "GET  /setlist/transitions", setlistsHandler.SetlistTransition)
	handleAuth(mux, "GET  /setlist/breaks", setlistsHandler.SetlistBreaks)
	handleAuth(mux, "GET  /setlist/items", setlistsHandler.SetlistItems)
	handleAuth(mux, "POST /setlist/delete/song", setlistsHandler.RemoveSong)
	handleAuth(mux, "POST /setlist/delete/transition", setlistsHandler.RemoveTransition)
	handleAuth(mux, "POST /setlist/delete/break", setlistsHandler.RemoveBreak)
	handleAuth(mux, "POST /setlist/dublicate", setlistsHandler.Duplicate)
	handleAuth(mux, "GET  /setlist/reorder", setlistsHandler.Reorder)
	handleAuth(mux, "POST /setlist/reorder/save", setlistsHandler.ReorderSave)
	handleAuth(mux, "GET  /setlist/time/songs", setlistsHandler.SongsTime)
	handleAuth(mux, "GET  /setlist/time/transitions", setlistsHandler.TransitionsTime)
	handleAuth(mux, "GET  /setlist/time/breaks", setlistsHandler.BreaksTime)
	handleAuth(mux, "GET  /setlist/time/items", setlistsHandler.ItemsTime)
	handleAuth(mux, "GET  /setlist/share/email", setlistsHandler.ShareEmailOptions)
	handleAuth(mux, "POST /setlist/share/email", setlistsHandler.ShareEmail)
	handleAuth(mux, "GET  /setlist/notes", setlistsHandler.Notes)
	handleAuth(mux, "GET  /setlist/notes/edit", setlistsHandler.NotesEdit)
	handleAuth(mux, "POST /setlist/notes/save", setlistsHandler.NotesSave)
	handleAuth(mux, "GET  /setlist/item/edit", setlistsHandler.ItemEdit)
	handleAuth(mux, "POST /setlist/item/save", setlistsHandler.ItemSave)
	handleAuth(mux, "GET  /setlist/item/cancel", setlistsHandler.ItemPopup)
	handleAuth(mux, "GET  /setlist/{id}/export/pdf", setlistsHandler.ExportPDF)

	handleAuth(mux, "GET  /transition", setlistsHandler.TransitionPage)
	handleAuth(mux, "GET  /transition/lyrics", setlistsHandler.TransitionLyrics)
	handleAuth(mux, "GET  /transition/notes", setlistsHandler.TransitionNotes)
	handleAuth(mux, "GET  /transition/text/edit", setlistsHandler.TransitionTextEdit)
	handleAuth(mux, "POST /transition/text/edit", setlistsHandler.TransitionTextEdit)
	handleAuth(mux, "GET  /transition/create", setlistsHandler.TransitionCreate)
	handleAuth(mux, "POST /transition/save", setlistsHandler.TransitionSave)
	handleAuth(mux, "GET  /transition/edit", setlistsHandler.TransitionEdit)
	handleAuth(mux, "POST /transition/update", setlistsHandler.TransitionUpdate)
	handleAuth(mux, "POST /transition/delete", setlistsHandler.TransitionDelete)

	handleAuth(mux, "GET  /break", setlistsHandler.BreakPage)
	handleAuth(mux, "GET  /break/notes", setlistsHandler.BreakNotes)
	handleAuth(mux, "GET  /break/notes/edit", setlistsHandler.BreakNotesEdit)
	handleAuth(mux, "POST /break/notes/edit", setlistsHandler.BreakNotesEdit)
	handleAuth(mux, "GET  /break/create", setlistsHandler.BreakCreate)
	handleAuth(mux, "POST /break/save", setlistsHandler.BreakSave)
	handleAuth(mux, "GET  /break/edit", setlistsHandler.BreakEdit)
	handleAuth(mux, "POST /break/update", setlistsHandler.BreakUpdate)
	handleAuth(mux, "POST /break/delete", setlistsHandler.BreakDelete)

	checklistStore := checklists.NewStore(db)
	eventsService := events.NewService(events.NewStore(db), r2Storage, imageService, notificationService, hub, checklistStore)
	eventsHandler := events.NewHandler(tmpl, imageService, filesService, eventsService)
	handleAuth(mux, "GET  /events", eventsHandler.EventsPage)
	handleAuth(mux, "GET  /events/create", eventsHandler.Create)
	handleAuth(mux, "POST /events/save", eventsHandler.Save)
	handleAuth(mux, "GET  /event", eventsHandler.Page)
	handleAuth(mux, "GET  /event/notes", eventsHandler.Notes)
	handleAuth(mux, "GET  /event/notes/edit", eventsHandler.NotesEdit)
	handleAuth(mux, "POST /event/notes/update", eventsHandler.NotesUpdate)
	handleAuth(mux, "GET  /event/edit", eventsHandler.Edit)
	handleAuth(mux, "POST /event/update", eventsHandler.Update)
	handleAuth(mux, "POST /event/checklists/add", eventsHandler.ChecklistAdd)
	handleAuth(mux, "POST /event/checklists/delete", eventsHandler.ChecklistDelete)
	handleAuth(mux, "POST /event/checklists/template/remove", eventsHandler.ChecklistTemplateRemove)
	handleAuth(mux, "POST /event/attendance", eventsHandler.EventAttendanceUpdate)
	handleAuth(mux, "POST /event/delete", eventsHandler.Delete)
	handleAuth(mux, "POST /event/delete/series/future", eventsHandler.DeleteSeriesFuture)
	handleAuth(mux, "POST /event/delete/series/all", eventsHandler.DeleteSeriesAll)
	handleAuth(mux, "POST /event/temp-art/add", eventsHandler.EventTempArt)
	handleAuth(mux, "DELETE /event/temp-art/delete", eventsHandler.EventTempArtDelete)
	handleAuth(mux, "GET  /event/share/email", eventsHandler.EmailShare)
	handleAuth(mux, "POST /event/share/email", eventsHandler.Email)

	goalsService := goals.NewService(goals.NewStore(db))
	goalsHandler := goals.NewHandler(tmpl, goalsService)
	handleAuth(mux, "GET  /goals", goalsHandler.Page)
	handleAuth(mux, "GET  /goals/create", goalsHandler.CreatePage)
	handleAuth(mux, "POST /goal/add", goalsHandler.Add)

	todosService := todos.NewService(todos.NewStore(db), notificationService, hub)
	todosHandler := todos.NewHandler(tmpl, todosService)

	handleAuth(mux, "GET  /todos", todosHandler.ListsPage)
	handleAuth(mux, "GET  /todo", todosHandler.Active)
	handleAuth(mux, "GET  /todo/all", todosHandler.All)
	handleAuth(mux, "GET  /todo/active", todosHandler.Active)
	handleAuth(mux, "GET  /todo/completed", todosHandler.Completed)
	handleAuth(mux, "GET  /todo/create", todosHandler.ListCreate)
	handleAuth(mux, "POST /todo/add", todosHandler.ListAdd)
	handleAuth(mux, "GET  /todo/info", todosHandler.Info)
	handleAuth(mux, "GET  /todo/edit", todosHandler.ListEdit)
	handleAuth(mux, "POST /todo/update", todosHandler.ListUpdate)
	handleAuth(mux, "POST /todo/delete", todosHandler.ListDelete)
	handleAuth(mux, "POST /todo/item/add", todosHandler.ItemAdd)
	handleAuth(mux, "GET /todo/item/edit", todosHandler.ItemEdit)
	handleAuth(mux, "POST /todo/item/update", todosHandler.ItemUpdate)
	handleAuth(mux, "POST /todo/item/complete", todosHandler.ItemComplete)
	handleAuth(mux, "POST /todo/item/reopen", todosHandler.ItemReopen)
	handleAuth(mux, "GET /todo/item/page", todosHandler.ItemPage)
	handleAuth(mux, "POST /todo/item/delete", todosHandler.ItemDelete)

	checklistsService := checklists.NewService(notificationService, hub, checklistStore)
	checklistsHandler := checklists.NewHandler(tmpl, checklistsService)

	handleAuth(mux, "GET /checklists", checklistsHandler.ChecklistsPage)
	handleAuth(mux, "GET /checklists/create", checklistsHandler.Create)
	handleAuth(mux, "POST /checklist/add", checklistsHandler.Add)
	handleAuth(mux, "GET /checklist", checklistsHandler.Page)
	handleAuth(mux, "GET /checklist/info", checklistsHandler.Info)
	handleAuth(mux, "GET /checklist/edit", checklistsHandler.Edit)
	handleAuth(mux, "POST /checklist/update", checklistsHandler.Update)
	handleAuth(mux, "POST /checklist/duplicate", checklistsHandler.Duplicate)
	handleAuth(mux, "POST /checklist/delete", checklistsHandler.Delete)
	handleAuth(mux, "POST /checklist/item/add", checklistsHandler.ItemAdd)
	handleAuth(mux, "GET /checklist/item/edit", checklistsHandler.ItemEdit)
	handleAuth(mux, "POST /checklist/item/update", checklistsHandler.ItemUpdate)
	handleAuth(mux, "POST /checklist/item/complete", checklistsHandler.ItemComplete)
	handleAuth(mux, "POST /checklist/item/reopen", checklistsHandler.ItemReopen)
	handleAuth(mux, "POST /checklist/reset", checklistsHandler.ChecklistReset)

	calendarService := calendar.NewService(calendar.NewStore(db))
	calendarHandler := calendar.NewHandler(tmpl, calendarService)

	handleAuth(mux, "GET /calendar", calendarHandler.Page)
	handleAuth(mux, "GET /calendar/subscribe", calendarHandler.Subscribe)
	handleAuth(mux, "GET /calendar/events", calendarHandler.Events)
	handleAuth(mux, "POST /api/calendar/feeds", calendarHandler.Feeds)

	calendarFeed := middleware.RequestID(middleware.MiddlewareRecover(middleware.RequestLogging(
		http.HandlerFunc(calendarHandler.Feed),
	)))
	mux.Handle("GET /calendar/feed/{token}", calendarFeed)
	mux.Handle("GET /calendar/feeds/{token}", calendarFeed)

	handleAuth(mux, "GET /files", filesHandler.List)
	handleAuth(mux, "GET /files/view", filesHandler.Page)
	handleAuth(mux, "POST /files/upload", filesHandler.Upload)
	handleAuth(mux, "POST /files/delete", filesHandler.Delete)

	handleAuth(mux, "GET /ws/notifications", websocketHandler.Notifications)
	handleAuth(mux, "GET /notifications", notificationHandler.Page)
	handleAuth(mux, "POST /notification", notificationHandler.Open)
	handleAuth(mux, "POST /notifications/mark-read", notificationHandler.MarkAllRead)

	handleAuth(mux, "GET /profile", profileHandler.Page)
	handleAuth(mux, "GET /profile/user", profileHandler.MemberPage)
	handleAuth(mux, "GET /profile/edit", profileHandler.Edit)
	handleAuth(mux, "POST /profile/update", profileHandler.Update)
	handleAuth(mux, "POST /profile/feedback", profileHandler.Feedback)
	handleAuth(mux, "GET /profile/email-verification-sent", profileHandler.VerificationEmailSent)
	handleAuth(mux, "POST /profile/add", profileHandler.AddPicture)

	handleAuth(mux, "GET /bands", bandsHandler.BandsPage)
	handleAuth(mux, "GET /band", bandsHandler.Page)
	handleUser(mux, "GET /band/create", bandsHandler.CreatePage)
	handleUser(mux, "POST /band/create", bandsHandler.Create)

	handleAuth(mux, "GET /band/add", bandsHandler.AddBandPage)
	handleAuth(mux, "POST /band/add", bandsHandler.Create)

	handleAuth(mux, "GET /band/edit", bandsHandler.Edit)
	handleAuth(mux, "POST /band/update", bandsHandler.Update)
	handleAuth(mux, "POST /band/image/add", bandsHandler.ImageAdd)
	handleAuth(mux, "GET /band/email-verification-sent", bandsHandler.EmailVerificationSent)
	handleAuth(mux, "POST /band/email/verification/resend", bandsHandler.EmailVerificationResend)
	handleAuth(mux, "POST /band/join", bandsHandler.Join)
	handleAuth(mux, "POST /band/switch", bandsHandler.Switch)
	handleAuth(mux, "POST /band/temp-art/add", bandsHandler.TempArtUpload)
	handleAuth(mux, "DELETE /band/temp-art/delete", bandsHandler.TempArtDelete)
	handleAuth(mux, "POST /band/member/remove", bandsHandler.RemoveMember)

	membersService := members.NewService(members.NewStore(db))
	membersHandler := members.NewHandler(tmpl, membersService)
	handleAuth(mux, "GET /members", membersHandler.Page)

	adminHandler := admin.NewHandler(tmpl, admin.NewStore(db))
	handleAuth(mux, "GET /admin", adminHandler.Page)
	handleAuth(mux, "GET /admin/user", adminHandler.UserPermissionsPage)
	handleAuth(mux, "POST /admin/user/save", adminHandler.UserPermissionsUpdate)
	handleAuth(mux, "POST /admin/access-code", registrationHandler.CreateAccessCode)

	settingsService := settings.NewService(authService.PasswordUpdate)
	settingsHandler := settings.NewHandler(tmpl, settingsService)
	handleAuth(mux, "GET /settings", settingsHandler.Page)

	handleAuth(mux, "GET /settings/notifications", notificationHandler.SettingsPage)
	handleAuth(mux, "POST /settings/notifications", notificationHandler.Update)

	handleAuth(mux, "GET /settings/password", settingsHandler.PasswordPage)
	handleAuth(mux, "POST /settings/password", settingsHandler.PasswordUpdate)

	helpHandler := help.NewHandler(tmpl)
	handleUser(mux, "GET /help", helpHandler.ServeHTTP)
	handleUser(mux, "GET /help/{feature}", helpHandler.ServeHTTP)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	address := "0.0.0.0:" + port

	server := &http.Server{
		Addr:              address,
		Handler:           protectedHandler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       60 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	slog.Info("server listening", "address", address)
	analytics.Logger().Info("bandplan server listening", "environment", appEnv)

	go func() {
		<-ctx.Done()

		shutdownCtx, cancel := context.WithTimeout(
			context.Background(),
			10*time.Second,
		)
		defer cancel()

		if err := server.Shutdown(shutdownCtx); err != nil {
			slog.Error("server shutdown failed", "error", err)
		}
	}()

	if err := server.ListenAndServe(); err != nil &&
		!errors.Is(err, http.ErrServerClosed) {
		slog.Error("server failed", "error", err)
		os.Exit(1)
	}

}

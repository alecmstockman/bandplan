package main

import (
	"bandplan/internal/accountverification"
	"bandplan/internal/admin"
	"bandplan/internal/bands"
	"bandplan/internal/calendar"
	"bandplan/internal/chats"
	"bandplan/internal/checklists"
	"bandplan/internal/files"
	"bandplan/internal/goals"
	"bandplan/internal/health"
	"bandplan/internal/help"
	"bandplan/internal/home"
	"bandplan/internal/images"
	"bandplan/internal/members"
	"bandplan/internal/notifications"
	"bandplan/internal/pages"
	"bandplan/internal/profile"
	"bandplan/internal/promotion"
	"bandplan/internal/reminders"
	"bandplan/internal/settings"
	"bandplan/internal/songs"
	"bandplan/internal/todos"
	"bandplan/internal/websocket"
	"bandplan/src/database"
	"bandplan/src/handlers"
	"bandplan/src/helpers"
	"bandplan/src/middleware"
	"bandplan/src/realtime"
	"bandplan/src/services"
	"bandplan/src/storage"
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

func handleAuth(mux *http.ServeMux, pattern string, handler http.HandlerFunc) {
	mux.Handle(
		pattern,
		middleware.RequestID(
			middleware.MiddlewareRecover(
				middleware.ClientIP(
					middleware.RequireAuth(
						middleware.RequestLogging(
							handler,
						),
					),
				),
			),
		),
	)
}

func handleUser(mux *http.ServeMux, pattern string, handler http.HandlerFunc) {
	mux.Handle(
		pattern,
		middleware.RequestID(
			middleware.MiddlewareRecover(
				middleware.ClientIP(
					middleware.RequireUser(
						middleware.RequestLogging(handler),
					),
				),
			),
		),
	)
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

	database.DB = database.ConnectDB()
	defer database.DB.Close()

	if err := database.DB.Ping(); err != nil {
		slog.Error("unable to connect to database", "error", err)
		os.Exit(1)
	}

	slog.Info("database connection successful")

	tmpl := helpers.HelperParseTemplates()

	r2Storage, err := storage.NewR2Storage(context.Background())
	if err != nil {
		slog.Error("unable to initialize R2 storage", "error", err)
		os.Exit(1)
	}

	hub := realtime.NewHub()
	go hub.Run()

	regLimiter := middleware.NewRegistrationLimiter()
	loginLimiter := middleware.NewLoginLimiter()
	loginEmailLimiter := middleware.NewLoginEmailLimiter()
	verificationEmailLimiter := middleware.NewVerificationEmailLimiter()
	verificationService := accountverification.NewService(database.DB)

	h := handlers.Handler{
		DB:                  database.DB,
		Tmpl:                tmpl,
		Storage:             r2Storage,
		Hub:                 hub,
		AccountVerification: verificationService,
		Services: &services.Service{
			DB:                database.DB,
			Storage:           r2Storage,
			LoginEmailLimiter: loginEmailLimiter,
			PushPresence:      hub.PushPresence,
		},
	}

	imageService := images.NewService(r2Storage)
	profileHandler := profile.NewHandler(tmpl, imageService, verificationService)

	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	go reminders.Run(ctx)

	mux := http.NewServeMux()

	fs := http.FileServer(http.Dir("./static"))
	mux.Handle("/static/", http.StripPrefix("/static/", fs))

	mux.HandleFunc("GET /health", health.Check)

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

	h.SessionCookieSecure = csrfSecure

	csrfProtection := csrf.Protect(
		key,
		csrf.Path("/"),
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
	notificationService := notifications.NewService()
	notificationHandler := notifications.NewHandler(tmpl, notificationService)
	handleAuth(mux, "POST /push/subscription", notificationHandler.PushSubscription)

	publicPages := pages.NewHandler(tmpl)
	mux.HandleFunc("GET  /terms", publicPages.Terms)
	mux.HandleFunc("GET  /privacy", publicPages.Privacy)
	mux.HandleFunc("GET  /install", publicPages.Install)

	mux.HandleFunc("GET  /password/reset", h.HandlerPasswordResetSendEmailPage)
	mux.HandleFunc("POST /password/reset", h.HandlerPasswordResetSendEmail)
	mux.HandleFunc("GET /password/reset/update", h.HandlerPasswordResetPage)
	mux.HandleFunc("POST /password/reset/update", h.HandlerPasswordReset)

	homeService := home.NewService()
	homeHandler := home.NewHandler(tmpl, homeService)

	handleAuth(mux, "GET /{$}", homeHandler.Page)
	handleAuth(mux, "GET /home", homeHandler.Page)

	mux.HandleFunc("GET /register/1", h.HandlerRegisterAccessCodePage)
	handleLimited(mux, "POST /register/1", h.HandlerRegisterAccessCodePage, regLimiter)
	mux.HandleFunc("GET  /register/2", h.HandlerRegisterUserInfoPage)
	handleLimited(mux, "POST /register/2", h.HandlerRegisterUserInfoPage, regLimiter)
	handleLimited(mux, "POST /register/2-submit", h.HandlerRegisterUserInfoSubmit, regLimiter)
	handleLimited(mux, "GET  /register/3", h.HandlerRegisterBandPage, regLimiter)
	handleLimited(mux, "POST /register/3", h.HandlerRegisterBandPage, regLimiter)
	handleLimited(mux, "POST /register/3-submit", h.HandlerRegisterBandPageSubmit, regLimiter)
	handleLimited(mux, "POST /register/4", h.HandlerRegisterPassword, regLimiter)

	mux.HandleFunc("GET  /register/5", h.HandlerRegisterEmail)
	mux.HandleFunc("GET  /email/verification/page", h.HandlerEmailVerificationPage)
	mux.HandleFunc("POST /email/verification", h.HandlerEmailVerification)
	mux.HandleFunc("GET /email/verification/resend", h.HandlerEmailVerificationResendPage)
	handleLimited(mux, "POST /email/verification/resend", h.HandlerEmailVerificationResend, verificationEmailLimiter)
	bandsService := bands.NewService(h.Services)
	bandsHandler := bands.NewHandler(tmpl, bandsService)
	mux.HandleFunc("GET  /band/email/verification/page", bandsHandler.EmailVerificationPage)
	mux.HandleFunc("POST /band/email/verification", bandsHandler.EmailVerification)

	mux.HandleFunc("GET   /login", h.HandlerLoginPage)
	handleLimited(mux, "POST  /login/enter", h.HandlerLogin, loginLimiter)
	mux.HandleFunc("POST /logout", h.HandlerLogout)

	websocketService := websocket.NewService(hub, h.Services.SendPushToUserWithContent)
	websocketHandler := websocket.NewHandler(websocketService)
	handleAuth(mux, "GET /ws/chat", websocketHandler.Chat)

	chatsService := chats.NewService(h.Services)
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

	filesService := files.NewService(r2Storage)
	songsService := songs.NewService(r2Storage, imageService, h.Services)
	songsHandler := songs.NewHandler(tmpl, imageService, filesService, songsService)
	handleAuth(mux, "GET  /songs", songsHandler.SongsPage)
	handleAuth(mux, "GET  /song/create", songsHandler.Create)
	handleAuth(mux, "POST /songs/temp-art/add", songsHandler.SongTempArt)
	handleAuth(mux, "DELETE /songs/temp-art/delete", songsHandler.SongTempArtDelete)
	handleAuth(mux, "POST /song/save", songsHandler.Save)
	handleAuth(mux, "GET  /songs/search", songsHandler.Search)
	handleAuth(mux, "GET  /songs/itunes/query", h.HandlerSongsITunesQueryPage)
	handleAuth(mux, "GET  /songs/itunes/download", h.HandlerSongsITunesQuery)
	handleAuth(mux, "GET  /songs/itunes/results", h.HandlerSongsITunesResults)
	handleAuth(mux, "POST /songs/itunes/create", h.HandlerSongsITunesResultsAddSong)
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
	handleAuth(mux, "POST /song/chart/delete", songsHandler.ChartDelte)

	handleAuth(mux, "GET  /setlists", h.HandlerSetlistsPage)
	handleAuth(mux, "GET  /setlists/add", h.HandlerSetlistsAddPage)
	handleAuth(mux, "POST /setlists/temp-art/add", h.HandlerSetlistsTempArt)
	handleAuth(mux, "DELETE /setlists/temp-art/delete", h.HandlerSetlistsTempArtDelete)
	handleAuth(mux, "POST /setlists/create", h.HandlerSetlistsCreate)
	handleAuth(mux, "POST /setlists/delete", h.HandlerSetlistsDelete)
	handleAuth(mux, "GET  /setlist", h.HandlerSetlistPage)
	handleAuth(mux, "GET  /setlist/info", h.HandlerSetlistInfoPage)
	handleAuth(mux, "GET  /setlist/info/notes/edit", h.HandlerSetlistInfoEditNotes)
	handleAuth(mux, "POST /setlist/info/notes/save", h.HandlerSetlistInfoSaveNotes)
	handleAuth(mux, "POST /setlist/add", h.HandlerSetlistAddSong)
	handleAuth(mux, "GET  /setlist/edit", h.HandlerSetlistEditPage)
	handleAuth(mux, "POST /setlist/update", h.HandlerSetlistUpdate)
	handleAuth(mux, "POST /setlist/delete", h.HandlerSetlistDeleteSong)
	handleAuth(mux, "POST /setlist/transition/delete", h.HandlerSetlistDeleteTransition)

	handleAuth(mux, "GET /setlist/add/songs", h.HandlerSetlistAddSongs)
	handleAuth(mux, "POST /setlist/add/songs/save", h.HandlerSetlistAddSongsSave)

	handleAuth(mux, "GET  /setlist/songs", h.HandlerSetlistSongs)
	handleAuth(mux, "GET  /setlist/transitions", h.HandlerSetlistTransitions)
	handleAuth(mux, "GET  /setlist/breaks", h.HandlerSetlistBreaks)
	handleAuth(mux, "GET  /setlist/items", h.HandlerSetlistItems)
	handleAuth(mux, "POST /setlist/delete/song", h.HandlerSetlistDeleteSong)
	handleAuth(mux, "POST /setlist/delete/transition", h.HandlerSetlistDeleteTransition)
	handleAuth(mux, "POST /setlist/delete/break", h.HandlerSetlistDeleteBreak)
	handleAuth(mux, "POST /setlist/dublicate", h.HandlerSetlistDuplicate)
	handleAuth(mux, "GET  /setlist/reorder", h.HandlerSetlistReorder)
	handleAuth(mux, "POST /setlist/reorder/save", h.HandlerSetlistReorderSave)
	handleAuth(mux, "GET  /setlist/time/songs", h.HandlerSetlistUpdateTimeButtonSongs)
	handleAuth(mux, "GET  /setlist/time/transitions", h.HandlerSetlistUpdateTimeButtonTransitions)
	handleAuth(mux, "GET  /setlist/time/breaks", h.HandlerSetlistUpdateTimeButtonBreaks)
	handleAuth(mux, "GET  /setlist/time/items", h.HandlerSetlistUpdateTimeButtonItems)
	handleAuth(mux, "GET  /setlist/share/email", h.HandlerSetlistShareEmailOptions)
	handleAuth(mux, "POST /setlist/share/email", h.HandlerSetlistShareEmail)
	handleAuth(mux, "GET  /setlist/notes", h.HandlerSetlistOpenNotesPage)
	handleAuth(mux, "GET  /setlist/notes/edit", h.HandlerSetlistEditNotesPage)
	handleAuth(mux, "POST /setlist/notes/save", h.HandlerSetlistSaveNotesPage)
	handleAuth(mux, "GET  /setlist/item/edit", h.HandlerSetlistEditInfoCard)
	handleAuth(mux, "POST /setlist/item/save", h.HandlerSetlistSaveInfoCard)
	handleAuth(mux, "GET  /setlist/item/cancel", h.HandlerSetlistPopupInfoCard)
	handleAuth(mux, "GET  /setlist/{id}/export/pdf", h.HandlerPrintSetist)

	handleAuth(mux, "GET  /transition", h.HandlerTransitionPage)
	handleAuth(mux, "GET  /transition/lyrics", h.HandlerTransitionLyrics)
	handleAuth(mux, "GET  /transition/notes", h.HandlerTransitionNotes)
	handleAuth(mux, "GET  /transition/text/edit", h.HandlerTransitionTextEdit)
	handleAuth(mux, "POST /transition/text/edit", h.HandlerTransitionTextEdit)
	handleAuth(mux, "GET  /transition/create", h.HandlerTransitionCreatePage)
	handleAuth(mux, "POST /transition/save", h.HandlerTransitionSave)
	handleAuth(mux, "GET  /transition/edit", h.HandlerTransitionEditPage)
	handleAuth(mux, "POST /transition/update", h.HandlerTransitionUpdate)
	handleAuth(mux, "POST /transition/delete", h.HandlerDeleteTransition)

	handleAuth(mux, "GET  /break", h.HandlerBreakPage)
	handleAuth(mux, "GET  /break/notes", h.HandlerBreakNotes)
	handleAuth(mux, "GET  /break/notes/edit", h.HandlerBreakNotesEdit)
	handleAuth(mux, "POST /break/notes/edit", h.HandlerBreakNotesEdit)
	handleAuth(mux, "GET  /break/create", h.HandlerBreakCreatePage)
	handleAuth(mux, "POST /break/save", h.HandlerBreakSave)
	handleAuth(mux, "GET  /break/edit", h.HandlerBreakEditPage)
	handleAuth(mux, "POST /break/update", h.HandlerBreakUpdate)
	handleAuth(mux, "POST /break/delete", h.HandlerDeleteBreak)

	handleAuth(mux, "GET  /events", h.HandlerEventsPage)
	handleAuth(mux, "GET  /events/create", h.HandlerEventCreate)
	handleAuth(mux, "POST /events/save", h.HandlerEventSave)
	handleAuth(mux, "GET  /event", h.HandlerEventPage)
	handleAuth(mux, "GET  /event/notes", h.HandlerEventNotes)
	handleAuth(mux, "GET  /event/notes/edit", h.HandlerEventNotesEdit)
	handleAuth(mux, "POST /event/notes/update", h.HandlerEventNotesUpdate)
	handleAuth(mux, "GET  /event/edit", h.HandlerEventEdit)
	handleAuth(mux, "POST /event/update", h.HandlerEventUpdate)
	handleAuth(mux, "POST /event/checklists/add", h.HandlerEventChecklistAdd)
	handleAuth(mux, "POST /event/checklists/delete", h.HandlerEventChecklistDelete)
	handleAuth(mux, "POST /event/checklists/template/remove", h.HandlerEventChecklistTemplateRemove)
	handleAuth(mux, "POST /event/attendance", h.HandlerEventAttendanceUpdate)
	handleAuth(mux, "POST /event/delete", h.HandlerEventDelete)
	handleAuth(mux, "POST /event/delete/series/future", h.HandlerEventDeleteSeriesFuture)
	handleAuth(mux, "POST /event/delete/series/all", h.HandlerEventDeleteSeriesAll)
	handleAuth(mux, "POST /event/temp-art/add", h.HandlerEventTempArt)
	handleAuth(mux, "DELETE /event/temp-art/delete", h.HandlerEventTempArtDelete)
	handleAuth(mux, "GET  /event/share/email", h.HandlerEventShareEmailOptions)
	handleAuth(mux, "POST /event/share/email", h.HandlerEventShareEmail)

	goalsService := goals.NewService()
	goalsHandler := goals.NewHandler(tmpl, goalsService)
	handleAuth(mux, "GET  /goals", goalsHandler.Page)
	handleAuth(mux, "GET  /goals/create", goalsHandler.CreatePage)
	handleAuth(mux, "POST /goal/add", goalsHandler.Add)

	todosService := todos.NewService(h.Services, hub)
	todosHandler := todos.NewHandler(tmpl, todosService)

	handleAuth(mux, "GET  /todos", todosHandler.ListsPage)
	handleAuth(mux, "GET  /todo", todosHandler.Active)
	handleAuth(mux, "GET  /todo/all", todosHandler.All)
	handleAuth(mux, "GET  /todo/active", todosHandler.Active)
	handleAuth(mux, "GET  /todo/completed", todosHandler.Completed)
	handleAuth(mux, "GET  /todo/create", todosHandler.CreatePage)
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

	checklistsService := checklists.NewService(h.Services, hub)
	checklistsHandler := checklists.NewHandler(tmpl, checklistsService)

	handleAuth(mux, "GET /checklists", checklistsHandler.HandlerChecklistsPage)
	handleAuth(mux, "GET /checklists/create", checklistsHandler.HandlerChecklistCreatePage)
	handleAuth(mux, "POST /checklist/add", checklistsHandler.HandlerChecklistAdd)
	handleAuth(mux, "GET /checklist", checklistsHandler.HandlerChecklistPage)
	handleAuth(mux, "GET /checklist/info", checklistsHandler.HandlerChecklistInfoPage)
	handleAuth(mux, "GET /checklist/edit", checklistsHandler.HandlerChecklistEditPage)
	handleAuth(mux, "POST /checklist/update", checklistsHandler.HandlerChecklistUpdate)
	handleAuth(mux, "POST /checklist/duplicate", checklistsHandler.HandlerChecklistDuplicate)
	handleAuth(mux, "POST /checklist/delete", checklistsHandler.HandlerChecklistDelete)
	handleAuth(mux, "POST /checklist/item/add", checklistsHandler.HandlerChecklistItemAdd)
	handleAuth(mux, "GET /checklist/item/edit", checklistsHandler.HandlerChecklistItemEdit)
	handleAuth(mux, "POST /checklist/item/update", checklistsHandler.HandlerChecklistItemUpdate)
	handleAuth(mux, "POST /checklist/item/complete", checklistsHandler.HandlerChecklistItemComplete)
	handleAuth(mux, "POST /checklist/item/reopen", checklistsHandler.HandlerChecklistItemReopen)
	handleAuth(mux, "POST /checklist/reset", checklistsHandler.HandlerChecklistReset)

	calendarService := calendar.NewService()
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

	promotionService := promotion.NewService()
	promotionHandler := promotion.NewHandler(tmpl, promotionService)
	handleAuth(mux, "GET /promotion", promotionHandler.Page)

	filesHandler := files.NewHandler(tmpl, filesService)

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

	membersService := members.NewService()
	membersHandler := members.NewHandler(tmpl, membersService)
	handleAuth(mux, "GET /members", membersHandler.Page)

	adminHandler := admin.NewHandler(tmpl)
	handleAuth(mux, "GET /admin", adminHandler.Page)
	handleAuth(mux, "GET /admin/user", adminHandler.UserPermissionsPage)
	handleAuth(mux, "POST /admin/user/save", adminHandler.UserPermissionsUpdate)
	handleAuth(mux, "POST /admin/access-code", h.HandlerCreateAccessCode)

	settingsHandler := settings.NewHandler(tmpl, h.Services.PasswordUpdate)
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

package bands

import (
	"bandplan/internal/auth"
	"bandplan/internal/images"
	requestlog "bandplan/internal/logging"
	"bandplan/internal/models"
	"bandplan/internal/tokens"
	"database/sql"
	"errors"
	"log"
	"log/slog"
	"net/http"
	"net/url"
	"strings"

	"github.com/google/uuid"
	"github.com/gorilla/csrf"
)

func (h *Handler) EmailVerificationSent(w http.ResponseWriter, r *http.Request) {
	authCtx, err := auth.FromContext(r.Context())
	if err != nil {
		http.Error(w, "Unable to load authenticated user", http.StatusInternalServerError)
		return
	}

	bandID := strings.TrimSpace(r.URL.Query().Get("band-id"))
	band, err := h.service.store.getBandByBandIDAndUserID(r.Context(), bandID, authCtx.User.UserID)
	if errors.Is(err, sql.ErrNoRows) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		http.Error(w, "Unable to load band", http.StatusInternalServerError)
		return
	}
	member, err := h.service.store.getMemberByID(r.Context(), band.BandID, authCtx.User.UserID)
	if err != nil {
		http.Error(w, "Unable to verify band access", http.StatusInternalServerError)
		return
	}
	if !member.EditBand {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	data := models.BandVerificationPage{
		CSRFToken: csrf.Token(r),
		BandID:    band.BandID,
		BandName:  band.Name,
		Email:     band.EmailAddress,
		Sent:      r.URL.Query().Get("delivery") != "failed",
	}
	if err := h.tmpl.ExecuteTemplate(w, "band-email-verification-sent.html", data); err != nil {
		http.Error(w, "Unable to load page", http.StatusInternalServerError)
	}
}

func (h *Handler) EmailVerificationResend(w http.ResponseWriter, r *http.Request) {
	authCtx, err := auth.FromContext(r.Context())
	if err != nil {
		http.Error(w, "Unable to load authenticated user", http.StatusInternalServerError)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 16*1024)
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Invalid form", http.StatusBadRequest)
		return
	}
	bandID := strings.TrimSpace(r.FormValue("band-id"))
	band, err := h.service.store.getBandByBandIDAndUserID(r.Context(), bandID, authCtx.User.UserID)
	if errors.Is(err, sql.ErrNoRows) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		http.Error(w, "Unable to load band", http.StatusInternalServerError)
		return
	}
	member, err := h.service.store.getMemberByID(r.Context(), band.BandID, authCtx.User.UserID)
	if err != nil {
		http.Error(w, "Unable to verify band access", http.StatusInternalServerError)
		return
	}
	if !member.EditBand {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	if err := h.service.resendEmailVerification(r.Context(), band); err != nil {
		slog.Error(
			"unable to resend band email verification", "request_id",
			requestlog.GetRequestID(r.Context()),
			"band_id", band.BandID,
			"error", err,
		)
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("* If the band email is unverified, a verification email will be sent *"))
}

func (h *Handler) EmailVerificationPage(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("Cache-Control", "no-store")
	data := models.BandVerificationPage{
		CSRFToken: csrf.Token(r),
		Token:     r.URL.Query().Get("token"),
	}
	if err := h.tmpl.ExecuteTemplate(w, "band-email-verification.html", data); err != nil {
		http.Error(w, "Unable to load page", http.StatusInternalServerError)
	}
}

func (h *Handler) EmailVerification(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 16*1024)
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Invalid form", http.StatusBadRequest)
		return
	}

	token := strings.TrimSpace(r.PostFormValue("token"))
	if !tokens.ValidateTokenLength(token) {
		http.Error(w, "Invalid verification request", http.StatusBadRequest)
		return
	}

	bandID, err := h.service.store.redeemVerificationCode(r.Context(), tokens.HashRegistrationCode(token))
	if err != nil {
		slog.Error(
			"unable to validate band email verification token", "request_id",
			requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to verify band email", http.StatusBadRequest)
		return
	}

	if err := h.tmpl.ExecuteTemplate(w, "band-email-verified.html", models.BandVerificationPage{BandID: bandID}); err != nil {
		http.Error(w, "Unable to load page", http.StatusInternalServerError)
	}
}

func (h *Handler) ImageAdd(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	authCtx, err := auth.FromContext(r.Context())
	if err != nil {
		slog.Error(
			"unable to load auth context",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to load authenticated user", http.StatusInternalServerError)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 12<<20)
	if err := r.ParseMultipartForm(10 << 20); err != nil {
		var sizeErr *http.MaxBytesError
		if errors.As(err, &sizeErr) {
			http.Error(w, "Upload too large", http.StatusRequestEntityTooLarge)
			return
		}

		http.Error(w, "Invalid multipart form", http.StatusBadRequest)
		return
	}
	defer r.MultipartForm.RemoveAll()

	bandID := strings.TrimSpace(r.FormValue("band-id"))
	if bandID == "" {
		http.Error(w, "Band is required", http.StatusBadRequest)
		return
	}

	band, err := h.service.store.getBandByBandIDAndUserID(r.Context(), bandID, authCtx.User.UserID)
	if errors.Is(err, sql.ErrNoRows) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		slog.Error(
			"unable to load band for profile image upload",
			"request_id", requestlog.GetRequestID(r.Context()),
			"user_id", authCtx.User.UserID,
			"band_id", bandID,
			"error", err,
		)
		http.Error(w, "Unable to load band", http.StatusInternalServerError)
		return
	}

	member, err := h.service.store.getMemberByID(r.Context(), band.BandID, authCtx.User.UserID)
	if err != nil {
		slog.Error(
			"unable to load band admin status",
			"request_id", requestlog.GetRequestID(r.Context()),
			"user_id", authCtx.User.UserID,
			"band_id", band.BandID,
			"error", err,
		)
		http.Error(w, "Unable to verify band access", http.StatusInternalServerError)
		return
	}
	if !member.EditBand {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	file, _, err := r.FormFile("band-image")
	if errors.Is(err, http.ErrMissingFile) {
		http.Error(w, "Band image is required", http.StatusBadRequest)
		return
	}
	if err != nil {
		http.Error(w, "Unable to read band image", http.StatusBadRequest)
		return
	}
	defer file.Close()

	imageID := uuid.NewString()
	browserPath, err := h.service.images.ServiceSaveBandImageVersions(r.Context(), file, imageID, band.Slug)
	if err != nil {
		slog.Error(
			"unable to save band profile images",
			"request_id", requestlog.GetRequestID(r.Context()),
			"band_id", band.BandID,
			"error", err,
		)
		images.WriteUploadError(w, err)
		return
	}

	if err := h.service.store.updateProfileImage(r.Context(), band.BandID, imageID, browserPath); err != nil {
		slog.Error(
			"unable to update band profile image",
			"request_id", requestlog.GetRequestID(r.Context()),
			"band_id", band.BandID,
			"error", err,
		)
		http.Error(w, "Unable to update band image", http.StatusInternalServerError)
		return
	}

	if band.ProfileImageID != "" {
		if err := h.service.images.ServiceDeleteBandImageVersions(r.Context(), band.ProfileImageID, band.Slug); err != nil {
			slog.Warn(
				"unable to delete old band profile images",
				"request_id", requestlog.GetRequestID(r.Context()),
				"band_id", band.BandID,
				"image_id", band.ProfileImageID,
				"error", err,
			)
		}
	}

	http.Redirect(w, r, "/band?band-id="+url.QueryEscape(band.BandID), http.StatusSeeOther)
}

func (h *Handler) TempArtUpload(w http.ResponseWriter, r *http.Request) {

	authCtx, err := auth.FromContext(r.Context())
	if err != nil {
		slog.Error(
			"unable to load auth context",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to load authenticated user", http.StatusInternalServerError)
		return
	}

	if !authCtx.User.Permissions.EditBand {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	band := authCtx.CurrentBand

	r.Body = http.MaxBytesReader(w, r.Body, 16*1024)

	err = r.ParseMultipartForm(10 << 20)
	if err != nil {
		log.Println("   Error parsing from while creating a new setlist: ", err)
		http.Error(w, "Unable to parse from", http.StatusBadRequest)
		return
	}

	imageID := ""
	previewURL := ""

	file, _, err := r.FormFile("artwork-path")
	if err != nil {
		if err != http.ErrMissingFile {
			log.Println("   Unable to read artwork file:", err)
			http.Error(w, "Unable to read artwork", http.StatusBadRequest)
			return
		}

		log.Println("   No setlist artwork uploaded")
	} else {
		defer file.Close()

		imageID = uuid.New().String()

		previewURL, err = h.service.images.ServiceSaveTempImage(r.Context(), file, imageID, band.Slug, "setlist")
		if err != nil {
			slog.Error(
				"unable to save temp image",
				"request_id", requestlog.GetRequestID(r.Context()),
				"path", r.URL.Path,
				"error", err,
			)
			images.WriteUploadError(w, err)
			return
		}
	}

	data := models.ArtworkPreviewData{
		ArtworkID:  imageID,
		PreviewURL: previewURL,
	}

	err = h.tmpl.ExecuteTemplate(w, "setlist_artwork_preview", data)
	if err != nil {
		http.Error(w, "Unable to render preview", http.StatusInternalServerError)
		return
	}

}

func (h *Handler) TempArtDelete(w http.ResponseWriter, r *http.Request) {

	authCtx, err := auth.FromContext(r.Context())
	if err != nil {
		slog.Error(
			"unable to load auth context",
			"request_id", requestlog.GetRequestID(r.Context()),
			"error", err,
		)
		http.Error(w, "Unable to load authenticated user", http.StatusInternalServerError)
		return
	}
	if !authCtx.User.Permissions.EditBand {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

}

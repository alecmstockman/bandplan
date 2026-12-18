package auth

import (
	"bandplan/internal/database"
	"bandplan/internal/models"
	"bandplan/internal/tokens"
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"errors"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/alexedwards/argon2id"
	"golang.org/x/crypto/argon2"
)

var ErrNoBand = errors.New("authenticated user has no band")

func AuthenticatedUserAndBand(r *http.Request) (models.User, models.Band, error) {

	bandID := strings.TrimSpace(r.URL.Query().Get("band-id"))

	cookie, err := r.Cookie("session_token")
	if err != nil {
		return models.User{}, models.Band{}, err
	}

	tokenHash := tokens.HashSessionToken(cookie.Value)

	user, band, err := database.SessionsTableGetUserAndBandByToken(r.Context(), tokenHash)
	if err == nil {
		if time.Since(user.LastActiveAt) >= 30*time.Minute {
			if err := database.UsersTableTouchLastActive(r.Context(), user.UserID); err != nil {
				slog.Warn(
					"unable to update user activity",
					"user_id", user.UserID,
					"error", err,
				)
			}
		}

		if band.BandID != bandID && bandID != "" {
			updated, newBand, newUser, err := database.SessionsTableSetCurrentBandReturnBand(r.Context(), tokenHash, user, bandID)
			if err != nil {
				return models.User{}, models.Band{}, fmt.Errorf("HelperGetAuthenticatedUserAndBand - band ID mismatch: %w", err)
			}
			if !updated {
				return models.User{}, models.Band{}, errors.New("unable to set current band for active session")
			}
			band = newBand
			user = newUser
		}

		return user, band, nil
	}
	if !errors.Is(err, sql.ErrNoRows) || user.UserID == "" {
		return models.User{}, models.Band{}, err
	}

	if bandID != "" {
		updated, band, user, err := database.SessionsTableSetCurrentBandReturnBand(r.Context(), tokenHash, user, bandID)
		if err != nil {
			return models.User{}, models.Band{}, fmt.Errorf("HelperGetAuthenticatedUserAndBand - set requested band: %w", err)
		}
		if !updated {
			return models.User{}, models.Band{}, errors.New("unable to set current band for active session")
		}
		return user, band, nil
	}

	band, err = database.BandsTableGetBandByUserID(user.UserID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return user, models.Band{}, ErrNoBand
		}
		return models.User{}, models.Band{}, err
	}

	updated, err := database.SessionsTableSetCurrentBand(tokenHash, user.UserID, band.BandID)
	if err != nil {
		return models.User{}, models.Band{}, err
	}
	if !updated {
		return models.User{}, models.Band{}, errors.New("unable to set current band for active session")
	}

	user, band, err = database.SessionsTableGetUserAndBandByToken(r.Context(), tokenHash)
	if err != nil {
		log.Println("   Unable to get user and band after setting current band: ", err)
		return models.User{}, models.Band{}, err
	}

	return user, band, nil
}

const (
	argonTime    uint32 = 3
	argonMemory  uint32 = 64 * 1024 // 64 MiB, measured in KiB
	argonThreads uint8  = 2
	argonKeyLen  uint32 = 32
	saltLength          = 16
)

func HashPassword(password string) (string, error) {
	salt := make([]byte, saltLength)

	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("generate password salt: %w", err)
	}

	hash := argon2.IDKey(
		[]byte(password),
		salt,
		argonTime,
		argonMemory,
		argonThreads,
		argonKeyLen,
	)

	encodedSalt := base64.RawStdEncoding.EncodeToString(salt)
	encodedHash := base64.RawStdEncoding.EncodeToString(hash)

	encodedPassword := fmt.Sprintf(
		"$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version,
		argonMemory,
		argonTime,
		argonThreads,
		encodedSalt,
		encodedHash,
	)

	return encodedPassword, nil
}

func PasswordValidateLength(password string) bool {
	if len(password) < 8 || len(password) > 255 {
		return false
	}
	return true
}

func runDummyArgon2Hash(password string) (bool, error) {
	passwordHash := "$argon2id$v=19$m=65536,t=3,p=2$Xmtvvc9bm1z0Fg1XAwMDnw$oDE9hEgCcT2bnwOPXHXG9T1EcxBxSq+fGFdG6+VpOgs"

	match, err := argon2id.ComparePasswordAndHash(password, passwordHash)
	return match, err
}

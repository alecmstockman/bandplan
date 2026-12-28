package auth

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestResetPasswordRollsBackTokenConsumptionWhenUserUpdateFails(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	const tokenHash, passwordHash, userID = "token-hash", "password-hash", "user-id"
	mock.ExpectBegin()
	mock.ExpectQuery(`DELETE FROM password_reset_tokens`).
		WithArgs(tokenHash).
		WillReturnRows(sqlmock.NewRows([]string{"user_id", "expires_at"}).
			AddRow(userID, time.Now().Add(time.Minute)))
	mock.ExpectExec(`UPDATE users`).
		WithArgs(passwordHash, userID).
		WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectRollback()

	if err := NewStore(db).resetPassword(context.Background(), tokenHash, passwordHash); !errors.Is(err, sql.ErrNoRows) {
		t.Errorf("reset password returned %v, want %v", err, sql.ErrNoRows)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

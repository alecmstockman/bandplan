package database

import (
	"database/sql"
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestEventsTableUpdateEventNotes(t *testing.T) {
	for _, test := range []struct {
		name string
		rows int64
		want error
	}{
		{"matching event", 1, nil},
		{"missing or other band event", 0, sql.ErrNoRows},
	} {
		t.Run(test.name, func(t *testing.T) {
			db, mock, err := sqlmock.New()
			if err != nil {
				t.Fatal(err)
			}
			originalDB := DB
			DB = db
			t.Cleanup(func() {
				DB = originalDB
				db.Close()
			})
			mock.ExpectExec(`UPDATE events\s+SET notes = \$1, updated_by = \$2, updated_at = CURRENT_TIMESTAMP\s+WHERE event_id = \$3 AND band_id = \$4`).
				WithArgs("line one\nline two", "user-id", "event-id", "band-id").
				WillReturnResult(sqlmock.NewResult(0, test.rows))
			err = EventsTableUpdateEventNotes(
				t.Context(), "event-id", "band-id", "user-id", "line one\nline two",
			)
			if !errors.Is(err, test.want) {
				t.Fatalf("update error = %v; want %v", err, test.want)
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Fatal(err)
			}
		})
	}
}

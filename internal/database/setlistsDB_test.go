package database

import (
	"context"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestSetlistExportLoadsLiveSongDetailsAndTuning(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	now := time.Now()
	mock.ExpectQuery(`(?s)SELECT.*FROM setlists.*EXISTS`).WithArgs("set", "band", "user").WillReturnRows(
		sqlmock.NewRows([]string{"id", "setlist_id", "band_id", "name", "slug", "explicit", "notes", "image_id", "artwork_path", "is_primary", "created_at", "created_by", "updated_at", "updated_by"}).
			AddRow(1, "set", "band", "Show", "show", false, "", "", "", false, now, "user", now, "user"))
	mock.ExpectQuery(`(?s)SELECT.*COALESCE\(so.tuning, t.tuning, ''\) AS tuning.*FROM setlist_items`).WithArgs("set", "band", "user").WillReturnRows(
		sqlmock.NewRows([]string{"id", "setlist_id", "item_id", "item_type", "position", "pause_after_seconds", "created_at", "created_by", "updated_at", "updated_by", "joined_item_id", "item_title", "length_seconds", "artwork_path", "bpm", "musical_key", "tuning"}).
			AddRow("one", "set", "song", "song", 1, 0, now, "user", now, "user", "song", "Promises", 208, "", 128, "A minor", "Drop D").
			AddRow("two", "set", "transition", "transition", 2, 0, now, "user", now, "user", "transition", "Intro", 30, "", 110, "E minor", "Standard"))
	setlist, err := SetlistsTableGetSetlistByIDAndUserID(context.Background(), db, "set", "band", "user")
	if err != nil {
		t.Fatal(err)
	}
	if len(setlist.Items) != 2 {
		t.Fatalf("items = %d", len(setlist.Items))
	}
	song := setlist.Items[0].Song
	if song.Tuning != "Drop D" || song.LiveBPM != 128 || song.LiveKey != "A minor" || song.LengthSeconds != 208 {
		t.Errorf("song export data = %+v", song)
	}
	if setlist.Items[1].Transition.Tuning != "Standard" {
		t.Error("transition tuning not loaded")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

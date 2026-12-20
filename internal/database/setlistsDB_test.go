package database

import (
	"bandplan/internal/models"
	"context"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestSetlistsTableCreateSetlistMakesFirstSetlistPrimary(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("create database mock: %v", err)
	}

	originalDB := DB
	DB = db
	t.Cleanup(func() {
		DB = originalDB
		db.Close()
	})

	setlist := models.Setlist{
		BandID:      "band-id",
		Name:        "First Setlist",
		Slug:        "first-setlist",
		CreatedBy:   "user-id",
		UpdatedBy:   "user-id",
		ArtworkID:   "",
		ArtworkPath: "",
	}

	mock.ExpectExec(`(?s)INSERT INTO setlists.*is_primary.*NOT EXISTS`).
		WithArgs(
			sqlmock.AnyArg(),
			setlist.BandID,
			setlist.Name,
			setlist.Slug,
			setlist.Explicit,
			setlist.Notes,
			setlist.ArtworkID,
			setlist.ArtworkPath,
			setlist.CreatedBy,
			setlist.UpdatedBy,
		).
		WillReturnResult(sqlmock.NewResult(1, 1))

	if err := SetlistsTableCreateSetlist(setlist); err != nil {
		t.Fatalf("create setlist: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("database expectations: %v", err)
	}
}

func TestSetlistsTableUpdateSetlistSwitchesPrimaryInTransaction(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("create database mock: %v", err)
	}

	originalDB := DB
	DB = db
	t.Cleanup(func() {
		DB = originalDB
		db.Close()
	})

	setlist := models.Setlist{
		SetlistID:   "setlist-id",
		BandID:      "band-id",
		Name:        "Primary Setlist",
		Slug:        "primary-setlist",
		Notes:       "notes",
		ArtworkID:   "artwork-id",
		ArtworkPath: "artwork-path",
		IsPrimary:   true,
		UpdatedBy:   "user-id",
	}

	mock.ExpectBegin()
	mock.ExpectExec(`(?s)UPDATE setlists.*SET is_primary = FALSE`).
		WithArgs(setlist.BandID, setlist.SetlistID, "user-id").
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`(?s)UPDATE setlists.*is_primary = \$7`).
		WithArgs(
			setlist.Name,
			setlist.Slug,
			setlist.Explicit,
			setlist.Notes,
			setlist.ArtworkID,
			setlist.ArtworkPath,
			setlist.IsPrimary,
			setlist.UpdatedBy,
			setlist.SetlistID,
			setlist.BandID,
			"user-id",
		).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()

	updated, err := SetlistsTableUpdateSetlist(setlist, "user-id")
	if err != nil {
		t.Fatalf("update setlist: %v", err)
	}
	if !updated {
		t.Fatal("update setlist returned false; want true")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("database expectations: %v", err)
	}
}

func TestSetlistExportLoadsLiveSongDetailsAndTuning(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	originalDB := DB
	DB = db
	t.Cleanup(func() { DB = originalDB; db.Close() })
	now := time.Now()
	mock.ExpectQuery(`(?s)SELECT.*FROM setlists.*EXISTS`).WithArgs("set", "band", "user").WillReturnRows(
		sqlmock.NewRows([]string{"id", "setlist_id", "band_id", "name", "slug", "explicit", "notes", "image_id", "artwork_path", "is_primary", "created_at", "created_by", "updated_at", "updated_by"}).
			AddRow(1, "set", "band", "Show", "show", false, "", "", "", false, now, "user", now, "user"))
	mock.ExpectQuery(`(?s)SELECT.*COALESCE\(so.tuning, t.tuning, ''\) AS tuning.*FROM setlist_items`).WithArgs("set", "band", "user").WillReturnRows(
		sqlmock.NewRows([]string{"id", "setlist_id", "item_id", "item_type", "position", "pause_after_seconds", "created_at", "created_by", "updated_at", "updated_by", "joined_item_id", "item_title", "length_seconds", "artwork_path", "bpm", "musical_key", "tuning"}).
			AddRow("one", "set", "song", "song", 1, 0, now, "user", now, "user", "song", "Promises", 208, "", 128, "A minor", "Drop D").
			AddRow("two", "set", "transition", "transition", 2, 0, now, "user", now, "user", "transition", "Intro", 30, "", 110, "E minor", "Standard"))
	setlist, err := SetlistsTableGetSetlistByIDAndUserID(context.Background(), "set", "band", "user")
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

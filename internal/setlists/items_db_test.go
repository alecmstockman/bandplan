package setlists

import (
	"bandplan/internal/database"
	"context"
	"testing"

	"bandplan/internal/models"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestSetlistItemsTableAddSongItemsAppendsSongs(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("create database mock: %v", err)
	}

	originalDB := database.DB
	database.DB = db
	t.Cleanup(func() {
		database.DB = originalDB
		db.Close()
	})

	songIDs := []string{"song-one", "song-two"}

	mock.ExpectBegin()
	mock.ExpectQuery(`(?s)SELECT s\.setlist_id.*FOR UPDATE OF s`).
		WithArgs("setlist-id", "band-id", "user-id").
		WillReturnRows(sqlmock.NewRows([]string{"setlist_id"}).AddRow("setlist-id"))
	mock.ExpectExec(`(?s)WITH requested_songs AS.*INSERT INTO setlist_items`).
		WithArgs(
			"setlist-id",
			sqlmock.AnyArg(),
			"user-id",
			"band-id",
			models.SetlistItemSong,
		).
		WillReturnResult(sqlmock.NewResult(0, 2))
	mock.ExpectCommit()

	err = SetlistItemsTableAddSongItems(
		context.Background(),
		"setlist-id",
		songIDs,
		"band-id",
		"user-id",
	)
	if err != nil {
		t.Fatalf("add songs: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("database expectations: %v", err)
	}
}

func TestSetlistItemsTableAddSongItemsRollsBackWhenSongIsInvalid(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("create database mock: %v", err)
	}

	originalDB := database.DB
	database.DB = db
	t.Cleanup(func() {
		database.DB = originalDB
		db.Close()
	})

	mock.ExpectBegin()
	mock.ExpectQuery(`(?s)SELECT s\.setlist_id.*FOR UPDATE OF s`).
		WithArgs("setlist-id", "band-id", "user-id").
		WillReturnRows(sqlmock.NewRows([]string{"setlist_id"}).AddRow("setlist-id"))
	mock.ExpectExec(`(?s)WITH requested_songs AS.*INSERT INTO setlist_items`).
		WithArgs(
			"setlist-id",
			sqlmock.AnyArg(),
			"user-id",
			"band-id",
			models.SetlistItemSong,
		).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectRollback()

	err = SetlistItemsTableAddSongItems(
		context.Background(),
		"setlist-id",
		[]string{"song-one", "invalid-song"},
		"band-id",
		"user-id",
	)
	if err == nil {
		t.Fatal("add songs returned nil; want an error")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("database expectations: %v", err)
	}
}

func TestSetlistItemsTableAddSongItemsAllowsEmptySelection(t *testing.T) {
	if err := SetlistItemsTableAddSongItems(
		context.Background(),
		"setlist-id",
		nil,
		"band-id",
		"user-id",
	); err != nil {
		t.Fatalf("add empty song selection: %v", err)
	}
}

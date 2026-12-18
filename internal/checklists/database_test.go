package checklists

import (
	"bandplan/internal/database"
	"bandplan/internal/models"
	"errors"
	"fmt"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestChecklistItemsTableGetItemsOrdersTemplatesByPosition(t *testing.T) {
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

	mock.ExpectQuery(`(?s)SELECT.*FROM checklist_items.*WHERE checklist_id = \$1.*ORDER BY is_complete ASC,.*CASE WHEN \(SELECT is_template OR source_template_id IS NOT NULL\s+FROM checklist_lists WHERE checklist_id = \$1\).*THEN NULL ELSE LOWER\(name\) END ASC,.*position ASC, id ASC`).
		WithArgs("checklist-id").
		WillReturnRows(sqlmock.NewRows([]string{"id"}))

	items, err := ChecklistItemsTableGetItems("checklist-id")
	if err != nil {
		t.Fatalf("get checklist items: %v", err)
	}
	if len(items) != 0 {
		t.Fatalf("got %d items; want 0", len(items))
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("database expectations: %v", err)
	}
}

func TestCreateTemplateItemsTransaction(t *testing.T) {
	for _, failItem := range []bool{false, true} {
		t.Run(fmt.Sprintf("item failure %v", failItem), func(t *testing.T) {
			db, mock, err := sqlmock.New()
			if err != nil {
				t.Fatal(err)
			}
			originalDB := database.DB
			database.DB = db
			t.Cleanup(func() { database.DB = originalDB; db.Close() })
			mock.ExpectBegin()
			mock.ExpectExec(`(?s)INSERT INTO checklist_lists`).WillReturnResult(sqlmock.NewResult(1, 1))
			first := mock.ExpectExec(`(?s)INSERT INTO checklist_items`).
				WithArgs(sqlmock.AnyArg(), "template-id", "Zebra", 0, "First", "user-id")
			if failItem {
				first.WillReturnError(errors.New("insert failed"))
				mock.ExpectRollback()
			} else {
				first.WillReturnResult(sqlmock.NewResult(1, 1))
				mock.ExpectExec(`(?s)INSERT INTO checklist_items`).
					WithArgs(sqlmock.AnyArg(), "template-id", "Apple", 1, "", "user-id").
					WillReturnResult(sqlmock.NewResult(2, 1))
				mock.ExpectCommit()
			}
			err = ChecklistListsTableCreateChecklist(models.Checklist{
				ChecklistID: "template-id", IsTemplate: true,
				Items: []models.ChecklistItem{{Name: "Zebra", Body: "First"}, {Name: "Apple"}},
			}, "user-id", "band-id")
			if (err != nil) != failItem {
				t.Fatalf("create error = %v, want failure %v", err, failItem)
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestChecklistItemsTableResetChecklist(t *testing.T) {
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

	checklistID := "checklist-id"
	userID := "user-id"
	bandID := "band-id"

	mock.ExpectBegin()
	mock.ExpectQuery(`(?s)SELECT checklist_id.*FROM checklist_lists.*checklist_id = \$1`).
		WithArgs(checklistID, userID, bandID).
		WillReturnRows(sqlmock.NewRows([]string{"checklist_id"}).AddRow(checklistID))
	mock.ExpectExec(`(?s)UPDATE checklist_lists.*is_complete = FALSE.*completed_at = NULL.*completed_by = NULL`).
		WithArgs(checklistID, userID).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`(?s)UPDATE checklist_items.*is_complete = FALSE.*completed_at = NULL.*completed_by = NULL`).
		WithArgs(checklistID, userID).
		WillReturnResult(sqlmock.NewResult(0, 3))
	mock.ExpectCommit()

	if err := ChecklistItemsTableResetChecklist(checklistID, userID, bandID); err != nil {
		t.Fatalf("reset checklist: %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("database expectations: %v", err)
	}
}

func TestChecklistItemsTableResetChecklistRejectsUnauthorizedUser(t *testing.T) {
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

	checklistID := "checklist-id"
	userID := "user-id"
	bandID := "band-id"

	mock.ExpectBegin()
	mock.ExpectQuery(`(?s)SELECT checklist_id.*FROM checklist_lists.*checklist_id = \$1`).
		WithArgs(checklistID, userID, bandID).
		WillReturnRows(sqlmock.NewRows([]string{"checklist_id"}))
	mock.ExpectRollback()

	err = ChecklistItemsTableResetChecklist(checklistID, userID, bandID)
	if !errors.Is(err, ErrChecklistNotFound) {
		t.Fatalf("reset checklist error = %v; want %v", err, ErrChecklistNotFound)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("database expectations: %v", err)
	}
}

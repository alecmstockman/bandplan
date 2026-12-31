package templates_test

import (
	"bandplan/internal/checklists"
	"bandplan/internal/models"
	"bandplan/internal/templates"
	"bytes"
	"io"
	"os"
	"strings"
	"testing"
)

func TestChecklistTemplatesRender(t *testing.T) {
	workingDirectory, err := os.Getwd()
	if err != nil {
		t.Fatalf("get working directory: %v", err)
	}
	if err := os.Chdir("../.."); err != nil {
		t.Fatalf("change to project root: %v", err)
	}
	t.Cleanup(func() {
		if err := os.Chdir(workingDirectory); err != nil {
			t.Errorf("restore working directory: %v", err)
		}
	})

	tmpl := templates.Parse()
	user := models.User{UserID: "user-id", TimeZone: "UTC"}
	band := models.Band{BandID: "band-id"}
	item := models.ChecklistItem{
		ItemID:      "item-id",
		ChecklistID: "checklist-id",
		Name:        "Pack cables",
	}

	pageData := checklists.ChecklistPageData{
		User: user,
		Band: band,
		Checklist: models.Checklist{
			ChecklistID: "checklist-id",
			Name:        "Show checklist",
			Items:       []models.ChecklistItem{item},
		},
	}
	if err := tmpl.ExecuteTemplate(io.Discard, "checklist.html", pageData); err != nil {
		t.Fatalf("render checklist page: %v", err)
	}

	listsData := checklists.ChecklistsPageData{
		User: user,
		Band: band,
		Checklists: []models.Checklist{{
			ChecklistID:    "checklist-id",
			Name:           "Show checklist",
			ItemCount:      2,
			CompletedCount: 1,
		}},
	}
	if err := tmpl.ExecuteTemplate(io.Discard, "checklists.html", listsData); err != nil {
		t.Fatalf("render checklists page: %v", err)
	}

	userID := user.UserID
	createData := checklists.ChecklistCreatePageData{
		User: user,
		Band: band,
	}
	if err := tmpl.ExecuteTemplate(io.Discard, "checklist-create.html", createData); err != nil {
		t.Fatalf("render checklist create page: %v", err)
	}
	editData := checklists.ChecklistCreatePageData{
		User: user,
		Band: band,
		Checklist: models.Checklist{
			ChecklistID: "checklist-id",
			Name:        "Show checklist",
			UserID:      &userID,
			BandID:      nil,
			AssignedTo:  &userID,
			DueTimezone: stringPointer("UTC"),
			SongID:      stringPointer("song-id"),
			SetlistID:   stringPointer("setlist-id"),
			EventID:     stringPointer("event-id"),
		},
		Songs:    []models.Song{{SongID: "song-id", Title: "Song"}},
		Setlists: []models.Setlist{{SetlistID: "setlist-id", Name: "Setlist"}},
		Events:   []models.Event{{EventID: "event-id", Name: "Event"}},
		Members:  []models.User{{UserID: userID}},
	}
	if err := tmpl.ExecuteTemplate(io.Discard, "checklist-create.html", editData); err != nil {
		t.Fatalf("render checklist edit page: %v", err)
	}

	for _, test := range []struct {
		name             string
		checklistID      string
		isTemplate       bool
		sourceTemplateID string
	}{
		{name: "create template", isTemplate: true},
		{name: "edit template", checklistID: "template-id", isTemplate: true},
		{name: "create checklist"},
		{name: "edit checklist", checklistID: "checklist-id"},
		{name: "create from template", sourceTemplateID: "template-id"},
	} {
		t.Run(test.name, func(t *testing.T) {
			data := checklists.ChecklistCreatePageData{
				User:             user,
				Band:             band,
				SourceTemplateID: test.sourceTemplateID,
				Checklist: models.Checklist{
					ChecklistID: test.checklistID,
					IsTemplate:  test.isTemplate,
				},
			}
			var output bytes.Buffer
			if err := tmpl.ExecuteTemplate(&output, "checklist-create.html", data); err != nil {
				t.Fatalf("render checklist form: %v", err)
			}
			for _, field := range []string{
				"checklist-assigned-to",
				"checklist-due-date",
				"checklist-due-time",
				"checklist-due-timezone",
				"checklist-song",
				"checklist-setlist",
			} {
				if present := strings.Contains(output.String(), `name="`+field+`"`); present == test.isTemplate {
					t.Errorf("field %s present = %v, want %v", field, present, !test.isTemplate)
				}
			}
			if !strings.Contains(output.String(), `name="checklist-owner"`) {
				t.Error("owner field missing")
			}
			wantEditor := test.isTemplate && test.checklistID == ""
			if present := strings.Contains(output.String(), `id="template-add-item"`); present != wantEditor {
				t.Errorf("item editor present = %v, want %v", present, wantEditor)
			}
			if present := strings.Contains(output.String(), `<dialog id="template-item-dialog"`); present != wantEditor {
				t.Errorf("item dialog present = %v, want %v", present, wantEditor)
			}
			if wantEditor {
				for _, markup := range []string{
					`>+ New Item</button>`,
					`id="template-item-save"`,
					`id="template-item-cancel"`,
					`type="hidden" name="template-item-name"`,
					`type="hidden" name="template-item-description"`,
					`data-action="edit"`,
					`aria-label="Move item up"`,
					`aria-label="Move item down"`,
				} {
					if !strings.Contains(output.String(), markup) {
						t.Errorf("item dialog editor missing %s", markup)
					}
				}
				if strings.Contains(output.String(), `class="template-item-body"`) {
					t.Error("item cards should not display descriptions")
				}
			}
			if test.isTemplate && strings.Contains(output.String(), `const assigneeRow`) {
				t.Error("template form includes script for absent assignee field")
			}
			if test.isTemplate {
				html := output.String()
				if strings.Contains(html, `>Event:</span>`) {
					t.Error("template form includes event row")
				}
				descriptionEnd := strings.Index(html, "</textarea>")
				hint := strings.Index(html, "Add checklists from templates on the event page.")
				if descriptionEnd == -1 || hint < descriptionEnd {
					t.Error("template event hint must appear below description")
				}
				if count := strings.Count(html, `class="card-divider-horizontal"`); count != 1 {
					t.Errorf("template form divider count = %d, want 1", count)
				}
			}
		})
	}

	itemData := checklists.ChecklistItemPage{
		User: user,
		Band: band,
		Item: item,
	}
	if err := tmpl.ExecuteTemplate(io.Discard, "checklist_item_edit", itemData); err != nil {
		t.Fatalf("render checklist item edit: %v", err)
	}
	if err := tmpl.ExecuteTemplate(io.Discard, "checklist_item_update", itemData); err != nil {
		t.Fatalf("render checklist item update: %v", err)
	}
}

func stringPointer(value string) *string {
	return &value
}

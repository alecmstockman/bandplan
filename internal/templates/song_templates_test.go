package templates

import (
	"bandplan/internal/models"
	"bytes"
	"strings"
	"testing"
)

func TestSongHeadersRender(t *testing.T) {
	t.Chdir("../..")
	tmpl := Parse()
	list := map[string]any{
		"User": models.User{
			UserID: "user-id", TimeZone: "UTC",
			Permissions: models.Permissions{CreateSongs: true},
		},
		"Band":  models.Band{BandID: "band-id"},
		"Songs": []models.SongSummary{{SongID: "song-id", Title: "Song Title", LengthSeconds: 120, OriginalKey: "-"}},
	}
	var output bytes.Buffer
	if err := tmpl.ExecuteTemplate(&output, "songs.html", list); err != nil {
		t.Fatalf("render template: %v", err)
	}
	html := output.String()
	for _, want := range []string{
		`<header class="chat-main-header" aria-label="Songs">`,
		`aria-level="1">Songs</div>`,
		`data-page-back aria-label="Back to previous page"`,
		`aria-controls="page-options-dialog"`,
		`aria-label="Songs options"`,
		`id="page-copy-link"`,
		`aria-controls="songs-help-dialog"`,
		`id="songs-help-dialog"`,
		`id="songs-help-title">Songs Help</h2>`,
		`class="songs-count">1 Song</span>`,
		`id="import-song-button"`,
		`class="page-add-button"`,
		`id="add-song-button"`,
		`aria-label="Add song"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("missing header content or action %q", want)
		}
	}
	if count, search := strings.Index(html, `class="songs-count"`), strings.Index(html, `class="songs-search-header"`); count < 0 || search < count {
		t.Error("expected song count above search")
	}
	if target, header := strings.Index(html, `<div class="songs-list-page">`), strings.Index(html, `<header class="chat-main-header"`); target < 0 || header < target {
		t.Error("expected the Songs header inside the import swap target")
	}

	var searchResults bytes.Buffer
	if err := tmpl.ExecuteTemplate(&searchResults, "songs-list.html", list); err != nil {
		t.Fatalf("render search results: %v", err)
	}
	for _, rows := range []string{html, searchResults.String()} {
		duration := strings.Index(rows, `<span class="song-card-duration">2:00</span>`)
		options := strings.Index(rows, `<div class="song-card-options">`)
		if duration < 0 || options < duration {
			t.Error("expected song duration before the options menu")
		}
		for _, unwanted := range []string{`class="song-index"`, `class="musical-key"`, `class="song-card-bottom-divider"`} {
			if strings.Contains(rows, unwanted) {
				t.Errorf("unexpected song row content %q", unwanted)
			}
		}
	}
}

func TestSongTextPagesRender(t *testing.T) {
	t.Chdir("../..")
	tmpl := Parse()
	for _, field := range []struct{ name, label string }{
		{"lyrics", "Lyrics"},
		{"notes", "Notes"},
		{"description", "Description"},
	} {
		for _, editing := range []bool{false, true} {
			name := field.name + "/view"
			templateName := "lyrics.html"
			if editing {
				name = field.name + "/edit"
				templateName = "song-text-edit.html"
			}
			t.Run(name, func(t *testing.T) {
				data := models.SongTextPageData{
					SongID: "song-id", SongTitle: "Song & Title",
					Field: field.name, Label: field.label,
					Value:     "First line\n<script>alert('unsafe')</script>",
					CSRFToken: "csrf-token", CanEdit: true, Editing: editing,
				}
				var output bytes.Buffer
				if err := tmpl.ExecuteTemplate(&output, templateName, data); err != nil {
					t.Fatalf("render template: %v", err)
				}
				html := output.String()
				for _, want := range []string{
					"<!DOCTYPE html>", `<html lang="en">`, "</html>",
					`id="song-text-page"`, `hx-history="false"`,
					`<h1>` + field.label + `</h1>`,
					`href="/song?song-id=song-id"`,
					`class="song-text-song-title">Song &amp; Title</h2>`,
					`/static/js/song-text.js`,
					`&lt;script&gt;`,
				} {
					if !strings.Contains(html, want) {
						t.Errorf("missing page content %q", want)
					}
				}
				if strings.Contains(html, "<script>alert(") {
					t.Error("song text rendered as executable HTML")
				}
				if editing {
					for _, want := range []string{
						`id="song-text-form"`, `hx-post="/song/text/update"`,
						`hx-select="#song-text-page"`,
						`name="field" value="` + field.name + `"`,
						`name="gorilla.csrf.Token" value="csrf-token"`,
						`id="song-text-value"`, `aria-label="` + field.label + `"`,
						`href="/song/` + field.name + `?song-id=song-id"`,
						`type="submit"`,
					} {
						if !strings.Contains(html, want) {
							t.Errorf("missing editor content %q", want)
						}
					}
				} else if !strings.Contains(html, `aria-label="Edit `+field.label+`"`) {
					t.Error("missing header edit action")
				}
			})
		}
	}
}

func TestSongTextPageHidesEditWithoutPermission(t *testing.T) {
	t.Chdir("../..")
	var output bytes.Buffer
	err := Parse().ExecuteTemplate(&output, "lyrics.html", models.SongTextPageData{
		SongID: "song-id", Field: "lyrics", Label: "Lyrics",
	})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(output.String(), "/song/text/edit") {
		t.Error("edit action visible without permission")
	}
}

func TestSongTextLinksReplacePage(t *testing.T) {
	t.Chdir("../..")
	var output bytes.Buffer
	err := Parse().ExecuteTemplate(&output, "song.html", models.SongPageData{
		Song: models.Song{SongID: "song-id", ChartLink: "/chart.pdf"},
	})
	if err != nil {
		t.Fatal(err)
	}
	html := output.String()
	if got := strings.Count(html, `hx-select="#song-text-page"`); got != 3 {
		t.Errorf("song text page selectors = %d; want 3", got)
	}
	if got := strings.Count(html, `hx-target=".content-box"`); got != 3 {
		t.Errorf("song text page targets = %d; want 3", got)
	}
}

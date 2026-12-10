package helpers

import (
	"bandplan/src/models"
	"bytes"
	"strings"
	"testing"
)

func TestSongHeadersRender(t *testing.T) {
	t.Chdir("../..")
	tmpl := HelperParseTemplates()
	song := models.Song{SongID: "song-id", Title: "Song Title", ChartLink: "/chart.pdf"}
	list := map[string]any{
		"User":  models.User{UserID: "user-id", TimeZone: "UTC"},
		"Band":  models.Band{BandID: "band-id"},
		"Songs": []models.SongSummary{{SongID: song.SongID, Title: song.Title}},
	}
	tests := []struct {
		name string
		data any
		want string
	}{
		{"songs.html", list, `class="page-header-title">Songs`},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var output bytes.Buffer
			if err := tmpl.ExecuteTemplate(&output, test.name, test.data); err != nil {
				t.Fatalf("render template: %v", err)
			}
			html := output.String()
			if !strings.Contains(html, `<header class="songs-header`) {
				t.Error("missing songs header")
			}
			if !strings.Contains(html, test.want) {
				t.Errorf("missing header content or action %q", test.want)
			}
		})
	}
}

func TestSongTextPagesRender(t *testing.T) {
	t.Chdir("../..")
	tmpl := HelperParseTemplates()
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
	err := HelperParseTemplates().ExecuteTemplate(&output, "lyrics.html", models.SongTextPageData{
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
	err := HelperParseTemplates().ExecuteTemplate(&output, "song.html", models.SongPageData{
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

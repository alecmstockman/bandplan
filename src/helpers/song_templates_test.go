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
	page := models.SongPageData{
		BackURL: "/songs",
		User:    models.User{UserID: "user-id", TimeZone: "UTC"},
		Band:    models.Band{BandID: "band-id"},
		Song:    song,
	}
	text := models.SongTextPageData{
		SongID: song.SongID, SongTitle: song.Title, Field: "lyrics", Label: "Lyrics",
	}
	list := map[string]any{
		"User": page.User, "Band": page.Band,
		"Songs": []models.SongSummary{{SongID: song.SongID, Title: song.Title}},
	}
	tests := []struct {
		name string
		data any
		want string
	}{
		{"songs.html", list, `class="page-header-title">Songs`},
		{"song.html", page, `id="open-song-options"`},
		{"song-chart.html", page, `aria-label="Open chart file"`},
		{"song-create.html", page, `class="page-header-title">Add Song`},
		{"song-edit.html", page, `class="page-header-title">Edit Song`},
		{"songs-add-itunes.html", models.SongImportFormData{Song: song}, `class="page-header-title">Add Song`},
		{"song-download.html", map[string]any{}, `class="page-header-title">Import a Song`},
		{"songs-itunes-results.html", map[string]any{}, `class="page-header-title">Search Results`},
		{"lyrics.html", text, `hx-get="/song/text/edit?song-id=song-id&field=lyrics"`},
		{"song-text-edit.html", text, `for="song-text-value"`},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var output bytes.Buffer
			if err := tmpl.ExecuteTemplate(&output, test.name, test.data); err != nil {
				t.Fatalf("render template: %v", err)
			}
			html := output.String()
			if !strings.Contains(html, `<header class="page-header`) {
				t.Error("missing shared page header")
			}
			if !strings.Contains(html, test.want) {
				t.Errorf("missing header content or action %q", test.want)
			}
		})
	}
}

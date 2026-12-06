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

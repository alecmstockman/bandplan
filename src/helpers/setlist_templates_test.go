package helpers

import (
	"bandplan/src/models"
	"bytes"
	"regexp"
	"strings"
	"testing"
)

func TestSetlistSongCardMenuOutsideLink(t *testing.T) {
	t.Chdir("../..")
	tmpl := HelperParseTemplates()
	linkPattern := regexp.MustCompile(`(?s)<a\s+class="setlist-song-card-main".*?</a>`)
	editPattern := regexp.MustCompile(`(?s)<button\s+class="setlist-popup-item setlist-popup-edit"\s+type="button"`)

	for _, name := range []string{"setlist_songs", "setlist_items", "setlist-update"} {
		for _, title := range []string{"Short Title", strings.Repeat("Long song title ", 20), strings.Repeat("UnbrokenTitle", 30)} {
			t.Run(name+"/"+title[:10], func(t *testing.T) {
				page := models.SetlistPage{
					Setlist: models.Setlist{
						SetlistID: "setlist-id",
						Items: []models.SetlistItem{{
							SetlistID: "setlist-id",
							ItemID:    "item-id",
							ItemType:  models.SetlistItemSong,
							Position:  1,
							Song: &models.Song{
								SongID:        "song-id",
								Title:         title,
								LengthSeconds: 180,
								LiveBPM:       120,
								LiveKey:       "C",
							},
						}},
					},
				}
				var output bytes.Buffer
				if err := tmpl.ExecuteTemplate(&output, name, page); err != nil {
					t.Fatalf("render template: %v", err)
				}
				html := output.String()
				link := linkPattern.FindString(html)
				if link == "" {
					t.Fatal("missing song link")
				}
				if !strings.Contains(link, title) || !strings.Contains(link, `class="setlist-card-length"`) {
					t.Error("song link must contain the title and duration")
				}
				if strings.Contains(link, "<button") || strings.Count(link, "<a") != 1 {
					t.Error("song link must not contain nested interactive controls")
				}
				afterLink := strings.TrimSpace(html[strings.Index(html, link)+len(link):])
				if !strings.HasPrefix(afterLink, `<div class="setlist-card-options">`) {
					t.Error("options must be a sibling immediately after the song link")
				}
				if !editPattern.MatchString(afterLink) {
					t.Error("edit action must be a non-submit button")
				}
			})
		}
	}
}

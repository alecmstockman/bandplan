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

func TestSetlistPermissionButtons(t *testing.T) {
	t.Chdir("../..")
	tmpl := HelperParseTemplates()
	buttons := regexp.MustCompile(`(?s)<button\b[^>]*>`)
	for _, allowed := range []bool{false, true} {
		page := models.SetlistPage{
			User: models.User{
				TimeZone: "UTC",
				Permissions: models.Permissions{
					CreateSetlists: allowed,
					EditSetlists:   allowed,
					DeleteSetlists: allowed,
				},
			},
			Setlist: models.Setlist{
				SetlistID: "setlist-id",
				Items: []models.SetlistItem{
					{ItemType: models.SetlistItemSong, Song: &models.Song{SongID: "song-id"}},
					{ItemType: models.SetlistItemTransition, Transition: &models.Transition{TransitionID: "transition-id"}},
					{ItemType: models.SetlistItemBreak, Break: &models.Break{BreakID: "break-id"}},
				},
			},
		}
		for _, name := range []string{"setlist.html", "setlist-info.html", "setlist_items", "setlist_info_notes", "setlist-reorder", "setlist-edit.html"} {
			t.Run(name+map[bool]string{false: "/denied", true: "/allowed"}[allowed], func(t *testing.T) {
				var output bytes.Buffer
				if err := tmpl.ExecuteTemplate(&output, name, page); err != nil {
					t.Fatalf("render template: %v", err)
				}
				checked := 0
				for _, button := range buttons.FindAllString(output.String(), -1) {
					if !strings.Contains(button, `hx-post="/setlist`) &&
						!strings.Contains(button, `hx-get="/setlist/item/edit`) &&
						!strings.Contains(button, `hx-get="/setlist/info/notes/edit`) &&
						!strings.Contains(button, `id="setlist-button-add"`) &&
						!strings.Contains(button, `id="setlist-button-reorder"`) &&
						!(name == "setlist-edit.html" && strings.Contains(button, `type="submit"`)) {
						continue
					}
					checked++
					if disabled := strings.Contains(button, "disabled"); disabled == allowed {
						t.Errorf("allowed=%v: unexpected disabled state: %s", allowed, button)
					}
				}
				if checked == 0 {
					t.Fatal("no permission-controlled buttons checked")
				}
			})
		}
	}
}

package helpers

import (
	"bandplan/src/models"
	"bytes"
	"regexp"
	"strings"
	"testing"
)

func TestSetlistHeadersCycleTogether(t *testing.T) {
	t.Chdir("../..")
	tmpl := HelperParseTemplates()
	headerPattern := regexp.MustCompile(`(?s)<div\s+class="setlist-content-header-section"\s+id="setlist-content-header-section-(count|time)"[^>]*>.*?</button>\s*</div>`)
	page := models.SetlistPage{
		User: models.User{TimeZone: "UTC"},
		Setlist: models.Setlist{
			SetlistID: "setlist-id",
			Items: []models.SetlistItem{
				{ItemType: models.SetlistItemSong, Song: &models.Song{SongID: "song-id", Title: "Fixture song", LengthSeconds: 180}},
				{ItemType: models.SetlistItemTransition, Transition: &models.Transition{TransitionID: "transition-id", Title: "Fixture transition", LengthSeconds: 30}},
				{ItemType: models.SetlistItemBreak, Break: &models.Break{BreakID: "break-id", Title: "Fixture break", LengthSeconds: 60}},
			},
		},
	}
	for _, empty := range []bool{false, true} {
		if empty {
			page.Setlist.Items = nil
		}
		for _, tc := range []struct {
			template, next, countLabel, timeLabel, count, duration, title string
			oob                                                           bool
		}{
			{"setlist.html", "songs", "Items", "Total", "3", "4:30", "", false},
			{"setlist_song_count", "transitions", "Songs", "Songs", "1", "3:00", "Fixture song", true},
			{"setlist_transition_count", "breaks", "Trans.", "Trans.", "1", "0:30", "Fixture transition", true},
			{"setlist_break_count", "items", "Breaks", "Breaks", "1", "1:00", "Fixture break", true},
			{"setlist_item_count", "songs", "Items", "Total", "3", "4:30", "", true},
		} {
			t.Run(tc.template+map[bool]string{false: "/populated", true: "/empty"}[empty], func(t *testing.T) {
				var output bytes.Buffer
				if err := tmpl.ExecuteTemplate(&output, tc.template, page); err != nil {
					t.Fatalf("render template: %v", err)
				}
				headers := headerPattern.FindAllStringSubmatch(output.String(), -1)
				if len(headers) != 2 {
					t.Fatalf("expected count and time headers, got %d", len(headers))
				}
				for _, header := range headers {
					label, value := tc.countLabel, tc.count
					if header[1] == "time" {
						label, value = tc.timeLabel, tc.duration
					}
					if empty {
						value = "0"
						if header[1] == "time" {
							value = "0:00"
						}
					}
					for _, expected := range []string{
						`hx-get="/setlist/` + tc.next + `?setlist-id=setlist-id"`,
						`hx-target=".setlist-content-box"`,
						`hx-swap="innerHTML"`,
						`class="setlist-content-header-top">` + value + `</p>`,
						`class="setlist-content-header-bottom">` + label + `</p>`,
					} {
						if !strings.Contains(header[0], expected) {
							t.Errorf("%s header missing %s", header[1], expected)
						}
					}
					if tc.oob && !strings.Contains(header[0], `hx-swap-oob="true"`) {
						t.Errorf("%s header must update out of band", header[1])
					}
				}
				if !empty {
					for _, title := range []string{"Fixture song", "Fixture transition", "Fixture break"} {
						want := tc.title == "" || tc.title == title
						if strings.Contains(output.String(), title) != want {
							t.Errorf("unexpected list filtering for %s", title)
						}
					}
				}
			})
		}
	}
}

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

func TestSetlistTransitionOptions(t *testing.T) {
	t.Chdir("../..")
	tmpl := HelperParseTemplates()
	page := models.SetlistPage{
		User: models.User{
			TimeZone:    "UTC",
			Permissions: models.Permissions{EditSetlists: true},
		},
		Setlist: models.Setlist{
			SetlistID: "setlist-id",
			Items: []models.SetlistItem{{
				ItemType:   models.SetlistItemTransition,
				Transition: &models.Transition{TransitionID: "transition-id", Title: "Transition"},
			}},
		},
	}
	link := regexp.MustCompile(`(?s)<a\s+class="setlist-song-card-main"\s+href="/transition\?[^"]+">.*?</a>`)
	dialog := regexp.MustCompile(`(?s)^<div class="setlist-card-options">.*?<dialog\b[^>]*>.*?</dialog>`)
	edit := regexp.MustCompile(`<button\s+class="setlist-popup-item setlist-popup-edit"\s+type="button"`)

	for _, name := range []string{"setlist.html", "setlist_transitions", "setlist_items", "setlist-update"} {
		t.Run(name, func(t *testing.T) {
			var output bytes.Buffer
			if err := tmpl.ExecuteTemplate(&output, name, page); err != nil {
				t.Fatal(err)
			}
			html := output.String()
			cardLink := link.FindStringIndex(html)
			if cardLink == nil || strings.Contains(html[cardLink[0]:cardLink[1]], "<button") {
				t.Fatal("transition link must exclude the options controls")
			}
			menu := dialog.FindString(strings.TrimSpace(html[cardLink[1]:]))
			deleteAction := `hx-post="/setlist/transition/delete"`
			if name == "setlist_transitions" {
				deleteAction = `hx-post="/setlist/delete/transition"`
			}
			if !edit.MatchString(menu) || !strings.Contains(menu, deleteAction) {
				t.Fatal("the dialog next to the transition link must contain the edit and delete actions")
			}
			if name == "setlist.html" {
				for _, asset := range []string{"/static/css/components/options-dialog.css", "/static/js/options-dialog.js"} {
					if !strings.Contains(html, asset) {
						t.Errorf("standalone setlist page missing %s", asset)
					}
				}
				if strings.Contains(html, "/static/css/pages/songs/") || strings.Contains(html, "/static/css/pages/events/") {
					t.Error("the setlist page must load without Songs or Events stylesheets")
				}
			}
		})
	}
}

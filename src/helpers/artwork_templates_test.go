package helpers

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

func TestArtworkFormsUseSharedProcessingFeedback(t *testing.T) {
	t.Chdir("../..")
	templates := []struct {
		path  string
		forms int
	}{
		{"templates/songs/song-create.html", 1},
		{"templates/songs/songs-add-itunes.html", 1},
		{"templates/songs/song-edit.html", 1},
		{"templates/events/event-create.html", 1},
		{"templates/events/event-edit.html", 1},
		{"templates/setlists/setlist-add.html", 1},
		{"templates/setlists/setlist-edit.html", 1},
		{"templates/chats/chat-image.html", 1},
		{"templates/bands/band-edit.html", 2},
		{"templates/profile/profile-edit.html", 2},
		{"templates/bands/band.html", 1},
		{"templates/profile/profile.html", 1},
	}
	for _, template := range templates {
		t.Run(template.path, func(t *testing.T) {
			content, err := os.ReadFile(template.path)
			if err != nil {
				t.Fatal(err)
			}
			if count := strings.Count(string(content), "data-artwork-form"); count != template.forms {
				t.Errorf("got %d processing-enabled forms, want %d", count, template.forms)
			}
			if strings.Contains(string(content), "savePopup.showModal()") {
				t.Error("legacy click-triggered saving modal should not remain")
			}
			immediate := strings.Count(string(content), "data-artwork-immediate")
			if template.forms == 2 && immediate != 1 {
				t.Error("profile/band image form should preserve immediate uploads")
			}
		})
	}
}

func TestArtworkPreviewTemplatesHaveNoMissingIndicatorReferences(t *testing.T) {
	t.Chdir("../..")
	tmpl := HelperParseTemplates()
	for _, name := range []string{
		"song_artwork_preview", "song_artwork_reset",
		"event_image_preview", "event_image_reset",
		"setlist_artwork_preview", "setlist_artwork_reset",
		"chat_artwork_preview", "chat_artwork_reset",
	} {
		t.Run(name, func(t *testing.T) {
			var output bytes.Buffer
			data := map[string]any{
				"ArtworkID": "image-id", "PreviewURL": "/preview.webp", "IsEdit": true,
			}
			if err := tmpl.ExecuteTemplate(&output, name, data); err != nil {
				t.Fatal(err)
			}
			if strings.Contains(output.String(), `hx-indicator="#artwork-upload-indicator"`) {
				t.Error("preview references a nonexistent upload indicator")
			}
		})
	}
}

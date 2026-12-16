package services

import (
	"bandplan/src/models"
	"bytes"
	"compress/zlib"
	"io"
	"math"
	"regexp"
	"strings"
	"testing"

	"github.com/signintech/gopdf"
)

func newSetlistTestPDF(t *testing.T) *gopdf.GoPdf {
	t.Helper()
	t.Chdir("../..")
	pdf := &gopdf.GoPdf{}
	pdf.Start(gopdf.Config{PageSize: *gopdf.PageSizeLetter})
	pdf.AddPage()
	for name, filename := range map[string]string{"regular": "Roboto-Regular.ttf", "bold": "Roboto-Bold.ttf"} {
		if err := pdf.AddTTFFont(name, "static/fonts/roboto-unhinted/"+filename); err != nil {
			t.Fatal(err)
		}
	}
	return pdf
}

func setlistTestSongs(count int, title string) models.Setlist {
	setlist := models.Setlist{Name: "Set"}
	for i := 0; i < count; i++ {
		setlist.Items = append(setlist.Items, models.SetlistItem{
			ItemType: models.SetlistItemSong,
			Song:     &models.Song{Title: title},
		})
	}
	return setlist
}

func TestFitSetlistPDFItems(t *testing.T) {
	tests := []struct {
		name      string
		count     int
		title     string
		wantScale float64
		wantFits  bool
	}{
		{"short list unchanged", 10, "Song", 1, true},
		{"last standard baseline fits", 17, "Song", 1, true},
		{"25 fit on one page", 25, "Song", 14.5 / 22, true},
		{"26 use standard sizing", 26, "Song", 1, false},
		{"minimum size paginates", 25, strings.Repeat("Long title ", 30), 14.0 / 22, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pdf := newSetlistTestPDF(t)
			items := setlistPDFItems(setlistTestSongs(tt.count, tt.title), models.SetlistPDFOptions{Numbered: true})
			layout, err := fitSetlistPDFItems(pdf, items, 512, 576)
			if err != nil {
				t.Fatal(err)
			}
			if layout.scale != tt.wantScale {
				t.Errorf("scale = %v; want %v", layout.scale, tt.wantScale)
			}
			if fits := layout.height <= 576; fits != tt.wantFits {
				t.Errorf("height = %v; fits = %v, want %v", layout.height, fits, tt.wantFits)
			}
			for i, item := range layout.items {
				for _, line := range item.lines {
					width := 0.0
					for _, run := range line {
						width += run.width
						if run.size < 14 {
							t.Errorf("song font below minimum: %v", run.size)
						}
					}
					if width+layout.textOffset > 512 {
						t.Errorf("item %d exceeds right margin", i)
					}
				}
			}
		})
	}
}

func TestSetlistPDFFitCountsVisibleItemsAndScalesStyles(t *testing.T) {
	pdf := newSetlistTestPDF(t)
	setlist := setlistTestSongs(23, "Song")
	setlist.Items = append(setlist.Items,
		models.SetlistItem{ItemType: models.SetlistItemTransition, Transition: &models.Transition{Title: "Transition"}},
		models.SetlistItem{ItemType: models.SetlistItemBreak, Break: &models.Break{Title: "Break"}},
		models.SetlistItem{ItemType: models.SetlistItemBreak, Break: &models.Break{Title: "Hidden"}},
	)
	// With breaks hidden, only 24 of 26 stored items are visible.
	items := setlistPDFItems(setlist, models.SetlistPDFOptions{Numbered: true, Transitions: true})
	if len(items) != 24 {
		t.Fatalf("visible count = %d; want 24", len(items))
	}
	layout, err := fitSetlistPDFItems(pdf, items, 512, 576)
	if err != nil {
		t.Fatal(err)
	}
	if layout.scale >= 1 || layout.height > 576 {
		t.Fatalf("expected one-page scaled layout, got scale %v height %v", layout.scale, layout.height)
	}
	transition := layout.items[len(layout.items)-1]
	for _, run := range transition.lines[0] {
		baseSize := 20.0
		if run.font == "regular" {
			baseSize = 18
		}
		if math.Abs(run.size-baseSize*layout.scale) > 1e-9 {
			t.Errorf("transition style not scaled proportionally: %+v", run)
		}
	}
	if items[0].runs[0].size != 22 {
		t.Error("fit trials mutated original item font sizes")
	}
	// Enabling breaks brings the count to 26 and must disable shrinking.
	allItems := setlistPDFItems(setlist, models.SetlistPDFOptions{Numbered: true, Transitions: true, Breaks: true})
	layout, err = fitSetlistPDFItems(pdf, allItems, 512, 576)
	if err != nil {
		t.Fatal(err)
	}
	if len(layout.items) != 26 || layout.scale != 1 {
		t.Errorf("26 visible items must use standard sizing: count %d scale %v", len(layout.items), layout.scale)
	}
}

func TestSetlistPDFFitRewrapsAtSmallerSizes(t *testing.T) {
	pdf := newSetlistTestPDF(t)
	items := setlistPDFItems(setlistTestSongs(25, "A moderately long song title with several extra words"), models.SetlistPDFOptions{Numbered: true})
	standard, err := layoutSetlistPDFItems(pdf, items, 512, 1)
	if err != nil {
		t.Fatal(err)
	}
	fitted, err := fitSetlistPDFItems(pdf, items, 512, 576)
	if err != nil {
		t.Fatal(err)
	}
	if len(standard.items[0].lines) <= len(fitted.items[0].lines) {
		t.Error("expected smaller fonts to reduce wrapped line count")
	}
	if fitted.height > 576 {
		t.Errorf("fitted height %v exceeds one page", fitted.height)
	}
}

func TestGenerateSetlistPDFFitting(t *testing.T) {
	for _, tt := range []struct {
		name  string
		count int
		title string
		pages int
		size  string
	}{
		{"25 shrink", 25, "Song", 1, "14.5"},
		{"26 standard", 26, "Song", 2, "22"},
		{"minimum fallback", 25, strings.Repeat("Long title ", 30), 0, "14"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Chdir("../..")
			data, err := (Service{}).GenerateSetlistPDF("Band", setlistTestSongs(tt.count, tt.title), models.SetlistPDFOptions{Numbered: true})
			if err != nil {
				t.Fatal(err)
			}
			pageCount := len(regexp.MustCompile(`/Type\s*/Page\b`).FindAll(data, -1))
			if tt.pages > 0 && pageCount != tt.pages {
				t.Errorf("got %d pages; want %d", pageCount, tt.pages)
			}
			if tt.pages == 0 && pageCount < 2 {
				t.Error("minimum-size fallback must paginate")
			}
			var content strings.Builder
			for _, match := range regexp.MustCompile(`(?s)\bstream\r?\n(.*?)\r?\nendstream`).FindAllSubmatch(data, -1) {
				reader, err := zlib.NewReader(bytes.NewReader(match[1]))
				if err != nil {
					continue
				}
				stream, err := io.ReadAll(reader)
				reader.Close()
				if err != nil {
					t.Fatal(err)
				}
				if bytes.Contains(stream, []byte("BT\n")) {
					content.Write(stream)
				}
			}
			for _, size := range []string{"20", "32", tt.size} {
				if !strings.Contains(content.String(), " "+size+" Tf") {
					t.Errorf("PDF missing expected %s-point text", size)
				}
			}
		})
	}
}

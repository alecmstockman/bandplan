package setlists

import (
	"bandplan/internal/models"
	"fmt"
	"math"
	"strings"

	"github.com/signintech/gopdf"
)

const setlistPDFSongFontSize = 22.0

func generatePDF(bandName string, setlist models.Setlist, options models.SetlistPDFOptions) ([]byte, error) {
	if setlist.Items == nil {
		return nil, fmt.Errorf("GenerateSetlistPDF - no songs in setlist")
	}
	pdf := gopdf.GoPdf{}
	pdf.Start(gopdf.Config{PageSize: *gopdf.PageSizeLetter})
	for name, file := range map[string]string{"regular": "Roboto-Regular.ttf", "bold": "Roboto-Bold.ttf"} {
		if err := pdf.AddTTFFont(name, "static/fonts/roboto-unhinted/"+file); err != nil {
			return nil, err
		}
	}
	const left = 42.0
	const width = 528.0
	const bottom = 716.0
	items := setlistPDFItems(setlist, options)
	songCount, total := 0, 0
	for _, item := range items {
		if item.song {
			songCount++
		}
		total += item.seconds
	}
	// The same measured header is repeated on overflow pages.
	addPage := func() (float64, error) {
		pdf.AddPage()
		draw := func(y float64, text, font string, size, textWidth float64) (float64, error) {
			lines, err := wrapSetlistPDFText(&pdf, []setlistPDFTextRun{{text: text, font: font, size: size}}, textWidth)
			if err != nil {
				return y, err
			}
			for _, line := range lines {
				if err := drawSetlistPDFLine(&pdf, left, y, line); err != nil {
					return y, err
				}
				y += size + 5
			}
			return y, nil
		}
		y, err := draw(44, capitalizeBandName(bandName), "bold", 12, width-90)
		if err != nil {
			return 0, err
		}
		y = math.Max(84, y+14)
		y, err = draw(y, setlist.Name, "bold", 29, width)
		if err != nil {
			return 0, err
		}
		if y > 600 {
			return 0, fmt.Errorf("setlist heading is too tall to print")
		}
		y -= 10
		rightText := func(y float64, text string) error {
			if err := pdf.SetFont("regular", "", 9); err != nil {
				return err
			}
			textWidth, err := pdf.MeasureTextWidth(text)
			if err != nil {
				return err
			}
			return drawSetlistPDFLine(&pdf, left+width-textWidth, y, []setlistPDFTextRun{{text: text, font: "regular", size: 9}})
		}
		if err := rightText(44, fmt.Sprintf("%d SONGS", songCount)); err != nil {
			return 0, err
		}
		if options.Length {
			if err := rightText(y, "Total length  "+setlistPDFDuration(total)); err != nil {
				return 0, err
			}
		}
		if err := drawSetlistPDFLine(&pdf, left, y, []setlistPDFTextRun{{text: "SETLIST", font: "regular", size: 9}}); err != nil {
			return 0, err
		}
		pdf.SetStrokeColor(218, 218, 218)
		pdf.SetLineWidth(0.6)
		pdf.Line(left, y+14, left+width, y+14)
		pdf.Line(left, 737, left+width, 737)
		if err := drawSetlistPDFLine(&pdf, left, 754, []setlistPDFTextRun{{text: "BandPlan", font: "regular", size: 9}}); err != nil {
			return 0, err
		}
		return y + 53, nil
	}
	y, err := addPage()
	if err != nil {
		return nil, err
	}
	pageTop := y
	layout, err := fitSetlistPDFItems(&pdf, items, width, bottom-y)
	if err != nil {
		return nil, fmt.Errorf("GenerateSetlistPDF - layout items: %w", err)
	}
	textX := left + layout.textOffset
	for _, item := range layout.items {
		if y+item.height > bottom && y > pageTop {
			y, err = addPage()
			if err != nil {
				return nil, err
			}
		}
		itemY := y
		previousOffset := 0.0
		for i, line := range item.lines {
			y = itemY + item.offsets[i]
			if y > bottom {
				y, err = addPage()
				if err != nil {
					return nil, err
				}
				itemY = y - item.offsets[i]
			}
			if i == 0 && item.number != "" {
				if err := pdf.SetFont("bold", "", setlistPDFSongFontSize*layout.scale); err != nil {
					return nil, err
				}
				numberWidth, err := pdf.MeasureTextWidth(item.number)
				if err != nil {
					return nil, err
				}
				if err := drawSetlistPDFLine(&pdf, left+layout.numberWidth-numberWidth, y, []setlistPDFTextRun{{text: item.number, font: "bold", size: setlistPDFSongFontSize * layout.scale}}); err != nil {
					return nil, err
				}
			}
			if err := drawSetlistPDFLine(&pdf, textX, y, line); err != nil {
				return nil, err
			}
			previousOffset = item.offsets[i]
		}
		y += item.advance - previousOffset
	}
	return pdf.GetBytesPdfReturnErr()
}

func capitalizeBandName(bandName string) string {
	if bandName == "" {
		return ""
	}
	splitName := strings.Split(bandName, " ")
	res := ""

	for _, word := range splitName {
		w := strings.ToUpper(word[:1]) + word[1:] + " "
		res += w
	}
	return strings.TrimSpace(res)
}

func drawSetlistPDFLine(pdf *gopdf.GoPdf, x, y float64, runs []setlistPDFTextRun) error {
	for _, run := range runs {
		if err := pdf.SetFont(run.font, "", run.size); err != nil {
			return err
		}
		pdf.SetXY(x, y)
		if err := pdf.Text(run.text); err != nil {
			return err
		}
		x += run.width
	}
	return nil
}

func setlistPDFDuration(seconds int) string {
	return fmt.Sprintf("%d:%02d", seconds/60, seconds%60)
}

type setlistPDFTextRun struct {
	text  string
	font  string
	size  float64
	width float64
}

type setlistPDFItem struct {
	number  string
	runs    []setlistPDFTextRun
	details []setlistPDFTextRun
	seconds int
	song    bool
}

type setlistPDFLaidOutItem struct {
	number  string
	lines   [][]setlistPDFTextRun
	offsets []float64
	height  float64
	advance float64
}

type setlistPDFLayout struct {
	items       []setlistPDFLaidOutItem
	scale       float64
	numberWidth float64
	textOffset  float64
	height      float64 // Distance from the first baseline to the last.
}

func setlistPDFItems(setlist models.Setlist, options models.SetlistPDFOptions) []setlistPDFItem {
	var items []setlistPDFItem
	count := 1
	for _, item := range setlist.Items {
		var entry setlistPDFItem
		var seconds, bpm int
		var key, tuning string
		switch item.ItemType {
		case models.SetlistItemSong:
			if !options.Songs || item.Song == nil {
				continue
			}
			entry.song = true
			entry.runs = []setlistPDFTextRun{{text: item.Song.Title, font: "bold", size: setlistPDFSongFontSize}}
			seconds, bpm, key, tuning = item.Song.LengthSeconds, item.Song.LiveBPM, item.Song.LiveKey, item.Song.Tuning
			if options.Numbered {
				entry.number = fmt.Sprintf("%d.", count)
				count++
			}
		case models.SetlistItemTransition:
			if !options.Transitions || item.Transition == nil {
				continue
			}
			entry.runs = []setlistPDFTextRun{
				{text: item.Transition.Title, font: "bold", size: 20},
				{text: "(transition)", font: "regular", size: 18},
			}
			seconds, bpm, key, tuning = item.Transition.LengthSeconds, item.Transition.BPM, item.Transition.Key, item.Transition.Tuning
		case models.SetlistItemBreak:
			if !options.Breaks || item.Break == nil {
				continue
			}
			entry.runs = []setlistPDFTextRun{{text: fmt.Sprintf("* %s *", item.Break.Title), font: "regular", size: 18}}
			seconds = item.Break.LengthSeconds
		default:
			continue
		}
		entry.seconds = max(0, seconds) + max(0, item.PauseAfterSeconds)
		if options.Length && seconds > 0 {
			entry.runs = append(entry.runs, setlistPDFTextRun{text: "(" + setlistPDFDuration(seconds) + ")", font: "bold", size: 16})
		}
		var details []string
		if options.Tempo && bpm > 0 {
			details = append(details, fmt.Sprintf("%d bpm", bpm))
		}
		if options.Key && strings.TrimSpace(key) != "" {
			details = append(details, strings.TrimSpace(key))
		}
		if options.Tuning && strings.TrimSpace(tuning) != "" {
			details = append(details, strings.TrimSpace(tuning))
		}
		if len(details) > 0 {
			entry.details = []setlistPDFTextRun{{text: strings.Join(details, "   /   "), font: "regular", size: 13}}
		}
		items = append(items, entry)
	}
	return items
}

// Try standard sizing first, then half-point song-size steps down to 14pt.
// Every trial rewraps the text because smaller fonts also reduce line counts.
func fitSetlistPDFItems(pdf *gopdf.GoPdf, items []setlistPDFItem, width, availableHeight float64) (setlistPDFLayout, error) {
	layout, err := layoutSetlistPDFItems(pdf, items, width, 1)
	if err != nil || len(items) > 25 || layout.height <= availableHeight {
		return layout, err
	}
	for songSize := setlistPDFSongFontSize - 0.5; songSize >= 14; songSize -= 0.5 {
		layout, err = layoutSetlistPDFItems(pdf, items, width, songSize/setlistPDFSongFontSize)
		if err != nil || layout.height <= availableHeight {
			return layout, err
		}
	}
	// At the minimum size, allow the renderer to paginate normally.
	return layout, nil
}

func layoutSetlistPDFItems(pdf *gopdf.GoPdf, items []setlistPDFItem, width, scale float64) (setlistPDFLayout, error) {
	layout := setlistPDFLayout{scale: scale}
	if err := pdf.SetFont("bold", "", setlistPDFSongFontSize*scale); err != nil {
		return layout, err
	}
	// Measure all numbers so the shared column accommodates proportional digits.
	for _, item := range items {
		if item.number == "" {
			continue
		}
		numberWidth, err := pdf.MeasureTextWidth(item.number)
		if err != nil {
			return layout, err
		}
		if numberWidth > layout.numberWidth {
			layout.numberWidth = numberWidth
		}
	}
	if layout.numberWidth > 0 {
		layout.textOffset = layout.numberWidth + 12*scale
	}
	for _, item := range items {
		runs := make([]setlistPDFTextRun, len(item.runs))
		for i, run := range item.runs {
			runs[i] = run
			runs[i].size *= scale
		}

		laidOut := setlistPDFLaidOutItem{number: item.number}
		lines, err := wrapSetlistPDFText(pdf, runs, width-layout.textOffset)
		if err != nil {
			return layout, err
		}
		laidOut.lines = lines
		for i := range lines {
			laidOut.offsets = append(laidOut.offsets, float64(i)*28*scale)
		}
		laidOut.height = laidOut.offsets[len(laidOut.offsets)-1]
		laidOut.advance = laidOut.height + 36*scale
		if len(item.details) > 0 {
			details := make([]setlistPDFTextRun, len(item.details))
			for i, run := range item.details {
				details[i] = run
				details[i].size *= scale
			}
			detailLines, err := wrapSetlistPDFText(pdf, details, width-layout.textOffset)
			if err != nil {
				return layout, err
			}
			detailY := laidOut.height + 23*scale
			for i, line := range detailLines {
				laidOut.lines = append(laidOut.lines, line)
				laidOut.offsets = append(laidOut.offsets, detailY+float64(i)*18*scale)
			}
			laidOut.height = laidOut.offsets[len(laidOut.offsets)-1]
			laidOut.advance = laidOut.height + 39*scale
		}
		layout.items = append(layout.items, laidOut)
		layout.height += laidOut.advance
	}
	if len(layout.items) > 0 {
		last := layout.items[len(layout.items)-1]
		layout.height -= last.advance - last.height
	}
	return layout, nil
}

// wrapSetlistPDFText measures each run in its own font, wrapping at words and
// falling back to rune boundaries for words wider than the text column.
func wrapSetlistPDFText(pdf *gopdf.GoPdf, runs []setlistPDFTextRun, maxWidth float64) ([][]setlistPDFTextRun, error) {
	if maxWidth <= 0 {
		return nil, fmt.Errorf("text column must have positive width")
	}
	lines := [][]setlistPDFTextRun{{}}
	lineWidth := 0.0
	newLine := func() {
		lines = append(lines, []setlistPDFTextRun{})
		lineWidth = 0
	}
	appendText := func(run setlistPDFTextRun, text string, width float64) {
		run.text, run.width = text, width
		lines[len(lines)-1] = append(lines[len(lines)-1], run)
		lineWidth += width
	}
	for _, run := range runs {
		if err := pdf.SetFont(run.font, "", run.size); err != nil {
			return nil, err
		}
		for _, word := range strings.Fields(run.text) {
			text := word
			if lineWidth > 0 {
				text = " " + word
			}
			width, err := pdf.MeasureTextWidth(text)
			if err != nil {
				return nil, err
			}
			if lineWidth+width <= maxWidth {
				appendText(run, text, width)
				continue
			}
			if lineWidth > 0 {
				newLine()
			}
			width, err = pdf.MeasureTextWidth(word)
			if err != nil {
				return nil, err
			}
			if width <= maxWidth {
				appendText(run, word, width)
				continue
			}

			chunk := ""
			chunkWidth := 0.0
			for _, char := range word {
				candidate := chunk + string(char)
				width, err := pdf.MeasureTextWidth(candidate)
				if err != nil {
					return nil, err
				}
				if width > maxWidth {
					if chunk == "" {
						return nil, fmt.Errorf("character %q exceeds text column width", char)
					}
					appendText(run, chunk, chunkWidth)
					newLine()
					candidate = string(char)
					width, err = pdf.MeasureTextWidth(candidate)
					if err != nil {
						return nil, err
					}
					if width > maxWidth {
						return nil, fmt.Errorf("character %q exceeds text column width", char)
					}
				}
				chunk, chunkWidth = candidate, width
			}
			appendText(run, chunk, chunkWidth)
		}
	}
	return lines, nil
}

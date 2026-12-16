package services

import (
	"bandplan/src/helpers"
	"bandplan/src/models"
	"fmt"
	"strings"

	"github.com/signintech/gopdf"
)

const setlistPDFSongFontSize = 22.0

func (s Service) GenerateSetlistPDF(bandName string, setlist models.Setlist, options models.SetlistPDFOptions) ([]byte, error) {

	pdf := gopdf.GoPdf{}

	const pageWidth = 612.0
	const pageHeight = 792.0

	pdf.Start(gopdf.Config{
		PageSize: gopdf.Rect{
			W: pageWidth,
			H: pageHeight,
		},
	})
	pdf.AddPage()

	y := 50.0

	if err := pdf.AddTTFFont("regular", "static/fonts/roboto-unhinted/Roboto-Regular.ttf"); err != nil {
		return nil, fmt.Errorf("GenerateSetlistPDF - add ttf font: %w", err)
	}

	if err := pdf.SetFont("regular", "", 20); err != nil {
		return nil, fmt.Errorf("GenerateSetlistPDF - set regular font: %w", err)
	}

	capitalBandName := helpers.CapitalizeBandName(bandName)

	pdf.SetXY(50, y)

	if err := pdf.Text(capitalBandName); err != nil {
		return nil, fmt.Errorf("GenerateSetlistPDF - set band name: %w", err)
	}

	if err := pdf.AddTTFFont("bold", "static/fonts/roboto-unhinted/Roboto-Bold.ttf"); err != nil {
		return nil, err
	}

	if err := pdf.SetFont("bold", "", 32); err != nil {
		return nil, err
	}

	width, err := pdf.MeasureTextWidth(setlist.Name)
	if err != nil {
		return nil, fmt.Errorf("GenerateSetlistPDF - measure text width: %w", err)
	}

	y = 120

	x := (pageWidth - width) / 2
	pdf.SetXY(x, y)

	if err := pdf.Text(setlist.Name); err != nil {
		return nil, err
	}

	pdf.SetLineWidth(1)
	pdf.Line(x, y+4, x+width, y+4)

	if setlist.Items == nil {
		return []byte{}, fmt.Errorf("GenerateSetlistPDF - no songs in setlist")
	}

	y += 36

	const (
		leftMargin  = 50.0
		rightMargin = 50.0
		pageBottom  = pageHeight - 60
		pageTop     = 100.0
	)

	items := setlistPDFItems(setlist, options)
	layout, err := fitSetlistPDFItems(&pdf, items, pageWidth-leftMargin-rightMargin, pageBottom-y)
	if err != nil {
		return nil, fmt.Errorf("GenerateSetlistPDF - layout items: %w", err)
	}

	lineHeight := 28 * layout.scale
	itemGap := 8 * layout.scale
	textX := leftMargin + layout.textOffset
	for _, item := range layout.items {
		// Keep the entire item together when it fits on a fresh page.
		// An unusually tall item starts on a fresh page and then splits.
		height := float64(len(item.lines)-1) * lineHeight
		if y+height > pageBottom && y > pageTop {
			pdf.AddPage()
			y = pageTop
		}

		for lineIndex, line := range item.lines {
			if y > pageBottom {
				pdf.AddPage()
				y = pageTop
			}
			if lineIndex == 0 && item.number != "" {
				if err := pdf.SetFont("bold", "", setlistPDFSongFontSize*layout.scale); err != nil {
					return nil, err
				}
				width, err := pdf.MeasureTextWidth(item.number)
				if err != nil {
					return nil, err
				}
				pdf.SetXY(leftMargin+layout.numberWidth-width, y)
				if err := pdf.Text(item.number); err != nil {
					return nil, err
				}
			}
			x := textX
			for _, run := range line {
				if err := pdf.SetFont(run.font, "", run.size); err != nil {
					return nil, err
				}
				pdf.SetXY(x, y)
				if err := pdf.Text(run.text); err != nil {
					return nil, fmt.Errorf("GenerateSetlistPDF - pdf.Text: %w", err)
				}
				x += run.width
			}
			y += lineHeight
		}
		y += itemGap
	}

	return pdf.GetBytesPdfReturnErr()
}

type setlistPDFTextRun struct {
	text  string
	font  string
	size  float64
	width float64
}

type setlistPDFItem struct {
	number string
	runs   []setlistPDFTextRun
}

type setlistPDFLaidOutItem struct {
	number string
	lines  [][]setlistPDFTextRun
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
		switch item.ItemType {
		case models.SetlistItemSong:
			entry.runs = []setlistPDFTextRun{{text: item.Song.Title, font: "bold", size: setlistPDFSongFontSize}}
			if options.Numbered {
				entry.number = fmt.Sprintf("%d.", count)
				count++
			}
		case models.SetlistItemTransition:
			if !options.Transitions {
				continue
			}
			entry.runs = []setlistPDFTextRun{
				{text: item.Transition.Title, font: "bold", size: 20},
				{text: "(transition)", font: "regular", size: 18},
			}
		case models.SetlistItemBreak:
			if !options.Breaks {
				continue
			}
			entry.runs = []setlistPDFTextRun{{text: fmt.Sprintf("* %s *", item.Break.Title), font: "regular", size: 18}}
		default:
			continue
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
		lines, err := wrapSetlistPDFText(pdf, runs, width-layout.textOffset)
		if err != nil {
			return layout, err
		}
		layout.items = append(layout.items, setlistPDFLaidOutItem{number: item.number, lines: lines})
		layout.height += (float64(len(lines))*28 + 8) * scale
	}
	if len(items) > 0 {
		layout.height -= 36 * scale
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

package services

import (
	"bandplan/src/helpers"
	"bandplan/src/models"
	"fmt"
	"strings"

	"github.com/signintech/gopdf"
)

func (s Service) GenerateSetlistPDF(bandName string, setlist models.Setlist, options models.SetlistPDFOptions) ([]byte, error) {

	fmt.Println("- GenerateSetlistPDF")
	fmt.Println("bandName: ", bandName)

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
		lineHeight  = 28.0
		itemGap     = 8.0
		numberGap   = 12.0
	)

	// Measure every number so even proportional digits and multi-digit numbers
	// fit in one column. All item text shares the column to its right.
	numberWidth := 0.0
	textX := leftMargin
	if options.Numbered {
		if err := pdf.SetFont("bold", "", 24); err != nil {
			return nil, err
		}
		songCount := 0
		for _, item := range setlist.Items {
			if item.ItemType != models.SetlistItemSong {
				continue
			}
			songCount++
			width, err := pdf.MeasureTextWidth(fmt.Sprintf("%d.", songCount))
			if err != nil {
				return nil, err
			}
			if width > numberWidth {
				numberWidth = width
			}
		}
		if songCount > 0 {
			textX += numberWidth + numberGap
		}
	}

	count := 1
	for _, item := range setlist.Items {
		var runs []setlistPDFTextRun
		number := ""
		switch item.ItemType {
		case models.SetlistItemSong:
			runs = []setlistPDFTextRun{{text: item.Song.Title, font: "bold", size: 24}}
			if options.Numbered {
				number = fmt.Sprintf("%d.", count)
				count++
			}
		case models.SetlistItemTransition:
			if !options.Transitions {
				continue
			}
			runs = []setlistPDFTextRun{
				{text: item.Transition.Title, font: "bold", size: 22},
				{text: "(transition)", font: "regular", size: 20},
			}
		case models.SetlistItemBreak:
			if !options.Breaks {
				continue
			}
			runs = []setlistPDFTextRun{{text: fmt.Sprintf("* %s *", item.Break.Title), font: "regular", size: 20}}
		default:
			continue
		}

		lines, err := wrapSetlistPDFText(&pdf, runs, pageWidth-rightMargin-textX)
		if err != nil {
			return nil, fmt.Errorf("GenerateSetlistPDF - wrap item: %w", err)
		}

		// Keep the entire item together when it fits on a fresh page.
		// An unusually tall item starts on a fresh page and then splits.
		height := float64(len(lines)-1) * lineHeight
		if y+height > pageBottom && y > pageTop {
			pdf.AddPage()
			y = pageTop
		}

		for lineIndex, line := range lines {
			if y > pageBottom {
				pdf.AddPage()
				y = pageTop
			}
			if lineIndex == 0 && number != "" {
				if err := pdf.SetFont("bold", "", 24); err != nil {
					return nil, err
				}
				width, err := pdf.MeasureTextWidth(number)
				if err != nil {
					return nil, err
				}
				pdf.SetXY(leftMargin+numberWidth-width, y)
				if err := pdf.Text(number); err != nil {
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
	size  int
	width float64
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

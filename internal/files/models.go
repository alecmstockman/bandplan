package files

import "bandplan/internal/models"

type BandFile struct {
	FileID   string
	BandID   string
	FileType string
	FileURL  string
}

type BandFileSlot struct {
	FileType string
	Label    string
	FileURL  string
}

func BandFileSlots() []BandFileSlot {
	return []BandFileSlot{
		{FileType: "stage_plot", Label: "Stage Plot"},
		{FileType: "input_list", Label: "Input List"},
		{FileType: "equipment_list", Label: "Equipment List"},
		{FileType: "epk_file", Label: "EPK File"},
	}
}

func BandFileLabel(fileType string) string {
	for _, slot := range BandFileSlots() {
		if slot.FileType == fileType {
			return slot.Label
		}
	}
	return ""
}

type FilesPageData struct {
	models.MenuPageData
	Files []BandFileSlot
}

type BandFilePageData struct {
	models.MenuPageData
	File  BandFile
	Label string
}

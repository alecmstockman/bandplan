package models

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
		{FileType: "epk_file", Label: "EPK File"},
		{FileType: "equipment_list", Label: "Equipment List"},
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
	MenuPageData
	Files []BandFileSlot
}

type BandFilePageData struct {
	MenuPageData
	File  BandFile
	Label string
}

package songs

import "bandplan/internal/models"

type SongImportFormData struct {
	models.Song
	ITunesTrackID int64
}

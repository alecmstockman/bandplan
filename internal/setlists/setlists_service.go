package setlists

import (
	"bandplan/internal/database"
	"bandplan/internal/models"
	"context"
	"database/sql"
	"errors"
	"fmt"
)

var (
	errLoadSetlist        = errors.New("unable to load setlist")
	errLoadSetlistBand    = errors.New("unable to load band")
	errLoadSetlistMembers = errors.New("unable to load band members")
	errLoadNotifications  = errors.New("unable to load notifications")
	errLoadPrimarySetlist = errors.New("unable to load primary setlist")
	errSetlistBand        = errors.New("setlist does not belong to the current band")
	errGenerateSetlistPDF = errors.New("unable to generate setlist PDF")
)

func (s Service) loadSetlistsPage(ctx context.Context, bandID, userID string) (models.SetlistData, error) {

	setlistSummaries, err := s.store.getSetlistSummariesByBandIDAndUserID(ctx, bandID, userID)
	if err != nil {
		return models.SetlistData{}, fmt.Errorf("unable to load setlist summaries: %w", err)
	}

	notifications, err := database.NotifTableGetNotificationsByUserID(ctx, s.store.db, bandID, userID)
	if err != nil {
		return models.SetlistData{}, fmt.Errorf("%w: %w", errLoadNotifications, err)
	}

	primarySetlist, err := s.store.getPrimarySetlistByIDAndUserID(ctx, bandID, userID)
	if errors.Is(err, sql.ErrNoRows) {
		primarySetlist = models.Setlist{}
	} else if err != nil {
		return models.SetlistData{}, fmt.Errorf("%w: %w", errLoadPrimarySetlist, err)
	}

	data := models.SetlistData{
		PrimarySetlist: primarySetlist,
		Setlists:       setlistSummaries,
		Notifications:  notifications,
	}

	return data, nil
}

func (s Service) loadAddSongPage(ctx context.Context, setlistID, bandID, userID string) (models.SetlistSongsAddPage, error) {

	songs, err := database.SongsTableGetAllSongsSummariesByBandID(ctx, s.store.db, bandID)
	if err != nil {
		return models.SetlistSongsAddPage{}, fmt.Errorf("unable to load songs: %w", err)
	}

	setlist, err := database.SetlistsTableGetSetlistByIDAndUserID(ctx, s.store.db, setlistID, bandID, userID)
	if err != nil {
		return models.SetlistSongsAddPage{}, fmt.Errorf("%w: %w", errLoadSetlist, err)
	}

	backURL := "/setlist?setlist-id=" + setlist.SetlistID

	data := models.SetlistSongsAddPage{
		Songs:   songs,
		Setlist: setlist,
		BackURL: backURL,
	}

	return data, nil
}

func (s Service) loadSetlistPage(ctx context.Context, setlistID, bandID, userID string) (models.SetlistPage, error) {
	setlist, err := database.SetlistsTableGetSetlistByIDAndUserID(ctx, s.store.db, setlistID, bandID, userID)
	if err != nil {
		return models.SetlistPage{}, fmt.Errorf("%w: %w", errLoadSetlist, err)
	}

	members, err := database.BandMembersGetMemberNameAndID(ctx, s.store.db, bandID, userID)
	if err != nil {
		return models.SetlistPage{}, fmt.Errorf("%w: %w", errLoadSetlistMembers, err)
	}

	return models.SetlistPage{Setlist: setlist, Members: members}, nil
}

func (s Service) loadSetlistEditPage(ctx context.Context, setlistID, bandID, userID string) (models.SetlistPage, error) {
	setlist, err := database.SetlistsTableGetSetlistByIDAndUserID(ctx, s.store.db, setlistID, bandID, userID)
	if err != nil {
		return models.SetlistPage{}, fmt.Errorf("%w: %w", errLoadSetlist, err)
	}
	if setlist.BandID != bandID {
		return models.SetlistPage{}, errSetlistBand
	}

	notifications, err := database.NotifTableGetNotificationsByUserID(ctx, s.store.db, bandID, userID)
	if err != nil {
		return models.SetlistPage{}, fmt.Errorf("unable to load notifications: %w", err)
	}

	return models.SetlistPage{Setlist: setlist, Notifications: notifications}, nil
}

func (s Service) loadSetlistShareEmailOptions(ctx context.Context, setlistID, bandID, userID string) (models.SetlistPage, error) {
	setlist, err := database.SetlistsTableGetSetlistByIDAndUserID(ctx, s.store.db, setlistID, bandID, userID)
	if err != nil {
		return models.SetlistPage{}, fmt.Errorf("%w: %w", errLoadSetlist, err)
	}

	band, err := database.BandsTableGetBandByBandID(ctx, s.store.db, bandID)
	if err != nil {
		return models.SetlistPage{}, fmt.Errorf("%w: %w", errLoadSetlistBand, err)
	}

	members, err := database.BandMembersGetMemberNameAndID(ctx, s.store.db, bandID, userID)
	if err != nil {
		return models.SetlistPage{}, fmt.Errorf("%w: %w", errLoadSetlistMembers, err)
	}

	return models.SetlistPage{Setlist: setlist, Band: band, Members: members}, nil
}

func (s Service) buildSetlistPDF(ctx context.Context, setlistID string, band models.Band, userID string, options models.SetlistPDFOptions) ([]byte, string, error) {
	setlist, err := database.SetlistsTableGetSetlistByIDAndUserID(ctx, s.store.db, setlistID, band.BandID, userID)
	if err != nil {
		return nil, "", fmt.Errorf("%w: %w", errLoadSetlist, err)
	}

	pdfBytes, err := generatePDF(band.Name, setlist, options)
	if err != nil {
		return nil, "", fmt.Errorf("%w: %w", errGenerateSetlistPDF, err)
	}

	return pdfBytes, setlist.Name, nil
}

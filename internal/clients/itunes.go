package clients

import (
	"bandplan/internal/models"
	"encoding/json"
	"fmt"
	"log"
	"strings"
)

func SearchITunesByArtist(band models.Band) (ITunesSearchResponse, error) {
	term := strings.ReplaceAll(band.Name, " ", "+")

	body, err := ITunesSearchByArtist(term)
	if err != nil {
		log.Println("   Unable to search iTunes by artist: ", err)
		return ITunesSearchResponse{}, err
	}

	var searchResponse ITunesSearchResponse

	err = json.Unmarshal(body, &searchResponse)
	if err != nil {
		return ITunesSearchResponse{}, err
	}

	return searchResponse, nil
}

func SearchITunesByArtistAndSong(artistName string, songName string) (ITunesSearchResponse, error) {
	term := artistName + " " + songName

	body, err := ITunesSearchByArtistAndSong(term)
	if err != nil {
		return ITunesSearchResponse{}, err
	}

	var searchResponse ITunesSearchResponse

	err = json.Unmarshal(body, &searchResponse)
	if err != nil {
		return ITunesSearchResponse{}, fmt.Errorf("unmarshal iTunes artist and song search response: %w", err)
	}

	return searchResponse, nil
}

func LookupITunesTrack(itunesID string) (ITunesSearchResponse, error) {
	body, err := ITunesSearchByITunesID(itunesID)
	if err != nil {
		return ITunesSearchResponse{}, err
	}

	var searchResponse ITunesSearchResponse

	err = json.Unmarshal(body, &searchResponse)
	if err != nil {
		return ITunesSearchResponse{}, fmt.Errorf("unmarshal iTunes ID lookup response: %w", err)
	}

	return searchResponse, nil
}

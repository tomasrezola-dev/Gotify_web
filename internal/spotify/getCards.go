package spotify

import (
	"encoding/json"
	"fmt"
	"net/http"
)

var currentOffset = 0

// esta funcion tiene como objetivo la obtencion de las primeras 15 canciones de la playlist de spotify.
func GetPlaylistTracks(accessToken string, inc int, playlistID string) (s []Card, offset int, err error) {

	url := "https://api.spotify.com/v1/playlists/" +
		playlistID + "/items?limit=15&offset=" + fmt.Sprintf("%d", currentOffset+inc)

	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, -1, err
	}
	currentOffset += inc

	req.Header.Set("Authorization", "Bearer "+accessToken)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, -1, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, -1, fmt.Errorf("Spotify HTTP %d", resp.StatusCode)
	}

	var result SongsItemsResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, -1, err
	}

	if len(result.Items) == 0 || result.Items[0].Item == nil {
		return nil, -1, fmt.Errorf("la playlist no tiene canciones disponibles")
	}

	var songs []Card
	for _, playlistItem := range result.Items {
		track := playlistItem.Item

		imageURL := ""

		if len(track.Album.Images) > 0 {
			imageURL = track.Album.Images[0].URL
		}

		artist := ""

		if len(track.Artists) > 0 {
			artist = track.Artists[0].Name
		}

		songs = append(songs, Card{
			ID:          track.ID,
			Name:        track.Name,
			ImageURL:    imageURL,
			URI:         track.URI,
			Description: artist,
		})
	}

	return songs, currentOffset, nil
}

// mediante esta funcion obtenemos las playlists del usuario,
// decodificamos la respuesta y devolvemos un array de Card con
// la informacion de cada playlist.
func GetPlaylists(accessToken string) (s []Card, err error) {
	url := "https://api.spotify.com/v1/me/playlists?limit=50&offset=0"

	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", "Bearer "+accessToken)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Spotify HTTP %d", resp.StatusCode)
	}

	var result PlaylistItemsResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	if len(result.Items) == 0 {
		return nil, fmt.Errorf("la playlist no tiene canciones disponibles")
	}

	var playlists []Card
	for _, playlistItem := range result.Items {

		playlists = append(playlists, Card{
			ID:          playlistItem.ID,
			Name:        playlistItem.Name,
			URI:         playlistItem.URI,
			ImageURL:    playlistItem.Images[0].URL,
			Description: fmt.Sprintf("%d canciones", playlistItem.Tracks.Total),
		})
	}

	return playlists, nil
}

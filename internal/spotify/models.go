package spotify

import "time"

//usamos para abstraer tanto canciones como playlists,
// ya que ambos comparten campos similares.
type Card struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	URI         string `json:"uri"`
	ImageURL    string `json:"image"`
	Description string `json:"description"`
}

//usamos para decodificar la respuesta de Spotify
// cuando pedimos las playlists del usuario.
type Playlist struct {
	ID     string  `json:"id"`
	Name   string  `json:"name"`
	URI    string  `json:"uri"`
	Images []Image `json:"images"`
	Tracks struct {
		Total int `json:"total"`
	} `json:"items"`
}

//usamos para decodificar la respuesta de Spotify
// ya que nos devuelve un array de playlists.
type PlaylistItemsResponse struct {
	Items []Playlist `json:"items"`
}

//usamos para decodificar la respuesta de Spotify
// cuando pedimos las canciones del usuario.
type Track struct {
	ID       string     `json:"id"`
	Name     string     `json:"name"`
	URI      string     `json:"uri"`
	Type     string     `json:"type"`
	Duration int        `json:"duration_ms"`
	Artists  []Artist   `json:"artists"`
	Album    Album      `json:"album"`
	AddedAt  *time.Time `json:"added_at"`
}

//usamos para decodificar la estructura de la respuesta
// de Spotify cuando pedimos las canciones de una playlist.
type SongsItemsResponse struct {
	Items []struct {
		Item *Track `json:"item"`
	} `json:"items"`
}

type Artist struct {
	Name string `json:"name"`
}

type Album struct {
	Name   string  `json:"name"`
	Images []Image `json:"images"`
}

type Image struct {
	URL    string `json:"url"`
	Height int    `json:"height"`
	Width  int    `json:"width"`
}

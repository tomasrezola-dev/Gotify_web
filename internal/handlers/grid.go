package handlers

import (
	"gotify_web/internal/spotify"
	"gotify_web/views"
	"net/http"
	"strconv"
	"strings"
)

var currentPlaylistID string

// esta funcion se encarga de manejar el get mediante offsets
// de las canciones de una playlist dada.
func GridHandler(w http.ResponseWriter, r *http.Request) {

	parts := strings.Split(r.URL.Path, "/")
	if len(parts) < 3 {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	offset, err := strconv.Atoi(parts[2])
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	if err := r.ParseForm(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	id := r.FormValue("id")

	token := spotify.GetToken()
	if token == nil {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
	if id == "" {
		id = currentPlaylistID
	} else {
		currentPlaylistID = id
	}

	songs, offset, err := spotify.GetPlaylistTracks(token.AccessToken, offset, id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	views.SongGrid(songs, offset).Render(r.Context(), w)
}

package handlers

import (
	"gotify_web/internal/spotify"
	"gotify_web/views"
	"net/http"
)

// esta funcion renderiza la vista principal de la aplicacion.
// Si el usuario no esta autenticado, lo redirige a la pagina de login.
func HomeHandler(w http.ResponseWriter, r *http.Request) {
	token := spotify.GetToken()
	if token == nil {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	//songs, _, err := spotify.GetPlaylistTracks(token.AccessToken, 0)
	playlists, err := spotify.GetPlaylists(token.AccessToken)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	views.Home(playlists).Render(r.Context(), w)
}

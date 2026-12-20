package handlers

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"gotify_web/internal/spotify"
	"log"
	"net/http"
)

// esta funcion tiene por objetivo iniciar el flujo de autenticación con Spotify.
// Genera un estado aleatorio para proteger contra ataques CSRF, guarda ese estado
// en una cookie y redirige al usuario a la página de autorización de Spotify.
func SpotifyLogin(w http.ResponseWriter, r *http.Request) {
	// Generamos un state aleatorio para proteger el flujo OAuth.
	randomBytes := make([]byte, 16)
	if _, err := rand.Read(randomBytes); err != nil {
		http.Error(w, "Error generando state", http.StatusInternalServerError)
		return
	}

	state := hex.EncodeToString(randomBytes)

	// Guardamos el state en una cookie temporal.
	http.SetCookie(w, &http.Cookie{
		Name:     "spotify_oauth_state",
		Value:    state,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})

	authURL, err := spotify.AuthorizationURL(state)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, authURL, http.StatusFound)
}

// esta funcion recibe la respuesta del flujo de autenticacion de spotify
// verfica el estado, obtiene codigo de autorizacion e intercambia dicho
// codigo por el token de acceso.
func SpotifyCallback(w http.ResponseWriter, r *http.Request) {
	// 1. Verificar si Spotify devolvió un error.
	if authError := r.URL.Query().Get("error"); authError != "" {
		http.Error(w, "Autorización rechazada: "+authError, http.StatusUnauthorized)
		return
	}

	// 2. Obtener el state recibido y la cookie original.
	state := r.URL.Query().Get("state")

	cookie, err := r.Cookie("spotify_oauth_state")
	if err != nil || state == "" || state != cookie.Value {
		http.Error(w, "State inválido", http.StatusBadRequest)
		return
	}

	// Invalidamos la cookie para que no se reutilice.
	http.SetCookie(w, &http.Cookie{
		Name:     "spotify_oauth_state",
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})

	// 3. Obtener el código de autorización.
	code := r.URL.Query().Get("code")
	if code == "" {
		http.Error(w, "No se recibió el código de autorización", http.StatusBadRequest)
		return
	}

	// 4. Intercambiar el código por los tokens.
	token, err := spotify.ExchangeCode(code)
	if err != nil {
		log.Println("ERROR SPOTIFY CALLBACK:", err)

		http.Error(
			w,
			"Error obteniendo tokens. Revisá la terminal del servidor.",
			http.StatusInternalServerError,
		)
		return
	}

	// 5. Guardar los tokens temporalmente.
	spotify.SaveToken(token)

	// 6. Redirigir al usuario a la página de inicio.
	http.Redirect(w, r, "/home", http.StatusSeeOther)
}

// esta funcion devuelve el token de acceso de spotify
// si el usuario esta autenticado
func SpotifyToken(w http.ResponseWriter, r *http.Request) {
	token := spotify.GetToken()

	if token == nil {
		http.Error(w, "Usuario no autenticado", http.StatusUnauthorized)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")

	json.NewEncoder(w).Encode(map[string]string{
		"access_token": token.AccessToken,
	})
}

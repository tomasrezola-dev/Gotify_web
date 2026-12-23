package spotify

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"
)

func getRedirectURI() string {
	uri := os.Getenv("SPOTIFY_REDIRECT_URI")
	if uri == "" {
		return "http://127.0.0.1:8080/auth/callback"
	}
	return uri
}

// usamos esta estructura para decodificar la respuesta
// de Spotify cuando intercambiamos el codigo de autorizacion
// por un token de acceso.
type TokenResponse struct {
	AccessToken  string `json:"access_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int    `json:"expires_in"`
	RefreshToken string `json:"refresh_token"`
	Scope        string `json:"scope"`
}

// armamos la URL definida por spotify para iniciar el flujo de autenticacion.
// esta URL incluye el client_id, el redirect_uri, los scopes y el state.
func AuthorizationURL(state string) (string, error) {
	clientID := os.Getenv("SPOTIFY_CLIENT_ID")
	if clientID == "" {
		return "", fmt.Errorf("falta configurar SPOTIFY_CLIENT_ID")
	}

	params := url.Values{}
	params.Set("client_id", clientID)
	params.Set("response_type", "code")
	params.Set("redirect_uri", getRedirectURI())
	params.Set("scope", strings.Join([]string{
		"playlist-read-private",
		"streaming",
		"user-read-private",
		"user-modify-playback-state",
		"playlist-read-collaborative",
		"playlist-read-private",
	}, " "))
	params.Set("state", state)

	return "https://accounts.spotify.com/authorize?" + params.Encode(), nil
}

// esta funcion envia un POST de intercambio de codigo por token a
// Spotify y decodifica la respuesta.
func ExchangeCode(code string) (*TokenResponse, error) {
	data := url.Values{}
	data.Set("grant_type", "authorization_code")
	data.Set("code", code)
	data.Set("redirect_uri", getRedirectURI())

	req, err := http.NewRequest(
		http.MethodPost,
		"https://accounts.spotify.com/api/token",
		strings.NewReader(data.Encode()),
	)
	if err != nil {
		return nil, err
	}

	clientID := os.Getenv("SPOTIFY_CLIENT_ID")
	clientSecret := os.Getenv("SPOTIFY_CLIENT_SECRET")
	if clientID == "" || clientSecret == "" {
		return nil, fmt.Errorf("faltan SPOTIFY_CLIENT_ID o SPOTIFY_CLIENT_SECRET")
	}
	req.SetBasicAuth(clientID, clientSecret)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	client := &http.Client{Timeout: 10 * time.Second}

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return nil, fmt.Errorf("Spotify HTTP %d; no se pudo leer respuesta: %w",
				resp.StatusCode, err)
		}

		return nil, fmt.Errorf(
			"Spotify HTTP %d: %s",
			resp.StatusCode,
			string(body),
		)
	}

	var token TokenResponse
	if err := json.NewDecoder(resp.Body).Decode(&token); err != nil {
		return nil, err
	}

	return &token, nil
}

// variable global que almacena el token del usuario mediante
// un mutex para evitar condiciones de carrera.
var (
	tokenMu      sync.RWMutex
	currentToken *TokenResponse
)

func SaveToken(token *TokenResponse) {
	tokenMu.Lock()
	defer tokenMu.Unlock()

	currentToken = token
}

func GetToken() *TokenResponse {
	tokenMu.RLock()
	defer tokenMu.RUnlock()

	return currentToken
}

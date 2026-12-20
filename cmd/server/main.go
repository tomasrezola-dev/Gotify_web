package main

import (
	"fmt"
	"gotify_web/internal/handlers"
	"log"
	"net/http"

	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Printf("No se pudo cargar .env: %v", err)
	}

	http.Handle(
		"/static/",
		http.StripPrefix(
			"/static/",
			http.FileServer(http.Dir("static")),
		),
	)

	port := ":8080"

	http.HandleFunc("/", handlers.SpotifyLogin)
	http.HandleFunc("/home", handlers.HomeHandler)
	http.HandleFunc("/auth/callback", handlers.SpotifyCallback)
	http.HandleFunc("/api/token", handlers.SpotifyToken)
	http.HandleFunc("/grid/", handlers.GridHandler)

	fmt.Printf("Servidor iniciado en http://127.0.0.1%s\n", port)

	err = http.ListenAndServe(port, nil)

	if err != nil {
		log.Fatalf("Error al iniciar el servidor: %v", err)
	}
}

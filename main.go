package main

import musica "musica/src"

import (
	"log"
	"net/http"

	appconfig "musica/src/config"
)

func main() {
	if err := appconfig.EnsureEnvVars(); err != nil {
		log.Fatalf("spotify credentials not configured: %v", err)
	}

	http.HandleFunc("/login", appconfig.HandleLogin)
	http.HandleFunc("/callback", appconfig.HandleCallback)
	http.HandleFunc("/me", appconfig.HandleMe)

	musica.StartServer()
	log.Println("Server listening on http://127.0.0.1:8000")
	log.Fatal(http.ListenAndServe(":8000", nil))
}
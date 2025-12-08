package main

import (
	"log"
	musica "musica/src"
	appconfig "musica/src/config"
	"net/http"
)

func main() {
	musica.StartServer()

	if err := appconfig.EnsureEnvVars(); err != nil {
		log.Fatalf("spotify credentials not configured: %v", err)
	}

	http.HandleFunc("/login", appconfig.HandleLogin)
	http.HandleFunc("/callback", appconfig.HandleCallback)
	http.HandleFunc("/me", appconfig.HandleMe)

	log.Println("Server listening on http://127.0.0.1:8000")
	log.Fatal(http.ListenAndServe(":8000", nil))

}

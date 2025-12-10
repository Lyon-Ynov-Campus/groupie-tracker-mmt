package musica

import (
	"fmt"
	"log"
	"net/http"
	"strings"

	appconfig "musica/src/config"
)

const serverAddr = "127.0.0.1:8000"

func StartServer() error { // local donc pas besoin de clé
	if err := appconfig.EnsureEnvVars(); err != nil {
		return fmt.Errorf("spotify credentials not configured: %w", err)
	}

	mux := http.NewServeMux()

	mux.HandleFunc("/", TourDebut)
	// mux.HandleFunc("/startparty", TourDebut)
	mux.HandleFunc("/configfin", TourEnd)
	mux.HandleFunc("/routetest", Test) //redirect de la route a "/"
	mux.HandleFunc("/struct", Category)
	mux.HandleFunc("/veriftour", VerifTour)
	mux.HandleFunc("/fin", TourMaxAtteintFin)
	mux.HandleFunc("/scoreboard", Scoreboard)

	mux.HandleFunc("/login", appconfig.HandleLogin)
	mux.HandleFunc("/callback", appconfig.HandleCallback)
	mux.HandleFunc("/me", appconfig.HandleMe)

	fs := http.FileServer(http.Dir("static"))
	mux.Handle("/static/", http.StripPrefix("/static/", fs))

	handler := enforceCanonicalHost(mux)

	log.Printf("Server listening on http://%s", serverAddr)
	return http.ListenAndServe(serverAddr, handler)
}

// made with AI to handle the canonical host problem
// still deosn't understand where was exactly the problem with localhost vs 127.0.0.1
func enforceCanonicalHost(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host := r.Host
		if strings.EqualFold(host, serverAddr) {
			next.ServeHTTP(w, r)
			return
		}

		target := "http://" + serverAddr + r.URL.RequestURI()
		http.Redirect(w, r, target, http.StatusTemporaryRedirect)
	})
}

package musica

import (
	"fmt"
	musica "musica/src/ws"
	"net/http"
)

func StartServer() { // local donc pas besoin de clé

	hub := musica.NewHub() //sinon trouve pas
	go hub.Run()

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Serveur WebSocket en ligne"))
	})

	http.HandleFunc("/test", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "pagetest/test.html")
	})

	http.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		musica.ServerWS(hub, w, r)
	})

	/*http.HandleFunc("/", pageA)
	http.HandleFunc("/music", Getmusic)
	http.HandleFunc("/veriftour", Veriftour2)
	http.HandleFunc("/finM", FinM)
	http.HandleFunc("/scoreboard", Scoreboard2)*/
	fmt.Println("Server lancé sur http://localhost:8000")

	http.ListenAndServe(":8000", nil)
}

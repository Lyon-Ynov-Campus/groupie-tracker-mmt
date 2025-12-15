package musica

import (
	"fmt"
	musica "musica/ws"
	"net/http"
)

func StartServer() { // local donc pas besoin de clé

	hub := musica.NewHub() //sinon trouve pas
	go hub.Run()
	http.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		musica.ServeWS(hub, w, r)
	})

	/*http.HandleFunc("/", pageA)
	http.HandleFunc("/music", Getmusic)
	http.HandleFunc("/veriftour", Veriftour2)
	http.HandleFunc("/finM", FinM)
	http.HandleFunc("/scoreboard", Scoreboard2)*/
	fmt.Println("Server lancé sur http://localhost:8080")

	http.ListenAndServe(":8000", nil)
}

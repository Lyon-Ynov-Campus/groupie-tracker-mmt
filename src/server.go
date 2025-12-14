package musica

import (
	"fmt"
	"net/http"
)

func StartServer() { // local donc pas besoin de clé

	http.HandleFunc("/", pageA)
	http.HandleFunc("/music", Getmusic)
	http.HandleFunc("/veriftour", Veriftour2)
	http.HandleFunc("/scoreboard", Scoreboard2)
	http.HandleFunc("/pret", pretT)
	http.HandleFunc("/reset", ResetP)
	fmt.Println("Server lancé sur http://localhost:8080")

	http.ListenAndServe(":8000", nil)
}

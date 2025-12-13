package musica

import (
	"fmt"
	"log"
	"net/http"
)

func StartServer() {

	http.HandleFunc("/", TourDebut)
	http.HandleFunc("/configfin", TourEnd)
	http.HandleFunc("/routetest", Test) //redirect de la route a "/" aide gabriel
	http.HandleFunc("/struct", Category)
	http.HandleFunc("/veriftour", VerifTour)
	http.HandleFunc("/fin", TourMaxAtteintFin)
	http.HandleFunc("/scoreboard", Scoreboard)
	http.HandleFunc("/point", Point)

	fmt.Println("Server lancé sur http://localhost:8080")

	fs := http.FileServer(http.Dir("static"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))

	log.Fatal(http.ListenAndServe(":8080", nil))

}

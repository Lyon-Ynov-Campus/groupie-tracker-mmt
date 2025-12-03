package musica

import (
	"fmt"
	"log"
	"net/http"
)

func StartServer() {
	// http.HandleFunc("/", LetterPrint)

	http.HandleFunc("/routetest", Test)

	//http.HandleFunc("/partie", GestionP)
	//http.HandleFunc("/answer", Result)

	http.HandleFunc("/", Category)

	fmt.Println("Server lancé sur http://localhost:8080")

	fs := http.FileServer(http.Dir("static"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))

	log.Fatal(http.ListenAndServe(":8080", nil))
}

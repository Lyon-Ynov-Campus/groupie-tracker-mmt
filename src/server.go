package musica

import (
	"fmt"
	"log"
	"net/http"
)

func StartServer() { // local donc pas besoin de clé

	http.HandleFunc("/", pageA)
	fmt.Println("Server lancé sur http://localhost:8080")

	fs := http.FileServer(http.Dir("static"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))

	log.Fatal(http.ListenAndServe(":8000", nil))
	// http.HandleFunc("/", LetterPrint)
}

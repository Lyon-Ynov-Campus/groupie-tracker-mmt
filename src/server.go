package musica

import (
	"fmt"
	"net/http"
)

func StartServer() {
	http.HandleFunc("/letter", LetterPrint)
	fmt.Println("Server lancé sur http://localhost:8080")
	fs := http.FileServer(http.Dir("static"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))

	http.ListenAndServe(":8080", nil)
}

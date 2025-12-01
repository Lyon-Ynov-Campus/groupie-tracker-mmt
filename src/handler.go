package musica

import (
	"html/template"
	"log"
	"net/http"
)

func LetterPrint(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFiles("index.html")

	if err != nil {
		log.Fatal(err)
	}
	tmpl.Execute(w, nil)
}

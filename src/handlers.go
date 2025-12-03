package musica

import (
	"html/template"
	"log"
	"net/http"
)

func loginHandler(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFiles("./Pages/login.html")
	if err != nil {
		log.Fatal(err)
	}

	tmpl.Execute(w, nil)
}

func registerHandler(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFiles("./Pages/register.html")
	if err != nil {
		log.Fatal(err)
	}

	tmpl.Execute(w, nil)
}

func chosegamesHandler(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFiles("./Pages/chosegames.html")
	if err != nil {
		log.Fatal(err)
	}

	tmpl.Execute(w, nil)
}

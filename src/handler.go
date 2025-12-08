package musica

import (
	"html/template"
	"net/http"
)

func pageA(w http.ResponseWriter, r *http.Request) {

	tmpl, err := template.ParseFiles("page/pageA.html")
	if err != nil {
		http.Error(w, "erreru de chargement", http.StatusInternalServerError)
		return
	}
	err = tmpl.Execute(w, nil)
	if err != nil {
		http.Error(w, "erreur d'execution", http.StatusInternalServerError)
	}
}

type Reponse struct {
	Nom string
}

func Getmusic(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFiles("page/music.html")
	if err != nil {
		http.Error(w, "erreru de chargement", http.StatusInternalServerError)
		return
	}
	err = tmpl.Execute(w, nil)
	if err != nil {
		http.Error(w, "erreur d'execution", http.StatusInternalServerError)
	}
}

var TourActu2 int = 0
var MaxTour2 = 4

func TourMaxAtteint2() bool {
	return TourActu2 >= MaxTour2
}

func Veriftour2(w http.ResponseWriter, r *http.Request) {
	TourActu2++
	if TourMaxAtteint2() {
		http.Redirect(w, r, "/music", http.StatusSeeOther)
		return
	}
	http.Redirect(w, r, "/finP", http.StatusSeeOther)
}

/*func finP(w http.ResponseWriter, r *http.Request) {

}*/

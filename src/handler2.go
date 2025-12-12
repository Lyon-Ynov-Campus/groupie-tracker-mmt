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
		http.Error(w, "erreur execution", http.StatusInternalServerError)
	}
}

func Getmusic(w http.ResponseWriter, r *http.Request) {

	if TourMaxAtteint2() {
		http.Redirect(w, r, "/scoreboard", http.StatusSeeOther)
		return
	}
	tmpl, err := template.ParseFiles("page/music.html")
	if err != nil {
		http.Error(w, "erreur de chargement", http.StatusInternalServerError)
		return
	}
	err = tmpl.Execute(w, nil)
	if err != nil {
		http.Error(w, "erreur exécution", http.StatusInternalServerError)
	}

}

type Reponse struct {
	Nom string
}

var TourActu2 int = 0
var MaxTour2 = 4
var scoreboard []Reponse

func TourMaxAtteint2() bool {
	return TourActu2 >= MaxTour2
}

func Veriftour2(w http.ResponseWriter, r *http.Request) {

	nom := r.FormValue("nom")
	scoreboard = append(scoreboard, Reponse{Nom: nom})

	TourActu2++
	if TourMaxAtteint2() {
		http.Redirect(w, r, "/scoreboard", http.StatusSeeOther)
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)

}

func FinM(w http.ResponseWriter, r *http.Request) {

}

func Scoreboard2(w http.ResponseWriter, r *http.Request) {

	tmpl, err := template.ParseFiles("page/scoreboard2.html")
	if err != nil {
		http.Error(w, "erreur chargement ", http.StatusInternalServerError)
		return
	}

	err = tmpl.Execute(w, scoreboard)
	if err != nil {
		http.Error(w, "erreur exécution", http.StatusInternalServerError)
	}

}

package musica

import (
	"html/template"
	"net/http"
	"time"
)

type Reponse struct {
	Reponse string
	Points  int
}

type Joueur struct {
	Nom   string
	Tours []Reponse
}

var joueurs []Joueur
var Jactuel int = 0 //pr index comme explicat° gabriel dnas petitbac
var TourActu2 int = 0
var MaxTour2 = 4

var Timerep time.Time

func pageA(w http.ResponseWriter, r *http.Request) {

	if r.Method == "POST" {
		nom := r.FormValue("joueur")

		joueurs = append(joueurs, Joueur{
			Nom:   nom,
			Tours: []Reponse{},
		})
		if len(joueurs) == 1 {
			Jactuel = 0
			TourActu2 = 0
		}

		http.Redirect(w, r, "/music", http.StatusSeeOther)
		return
	}

	tmpl, err := template.ParseFiles("page/pageA.html")
	if err != nil {
		http.Error(w, "erreur de chargement", http.StatusInternalServerError)
		return
	}
	tmpl.Execute(w, nil)

}

func Getmusic(w http.ResponseWriter, r *http.Request) {

	if TourMaxAtteint2() {
		http.Redirect(w, r, "/scoreboard", http.StatusSeeOther)
		return
	}

	Timerep = time.Now() //recopie du petitbac si jamais voir si probl comme gene de L

	tmpl, err := template.ParseFiles("page/music.html")
	if err != nil {
		http.Error(w, "erreur chargement", http.StatusInternalServerError)
		return
	}
	tmpl.Execute(w, nil)

}

func TourMaxAtteint2() bool {
	return Jactuel >= len(joueurs)
}

func Veriftour2(w http.ResponseWriter, r *http.Request) {
	reponse := r.FormValue("reponse")

	Tecoule := time.Since(Timerep) //durée de rep (exemple 2 de geeksforgeeks internet)
	sec := int(Tecoule.Seconds())  //durée en nbr de sec genre 2sec donc 15-2 etc (exemple 1 de geeksforgeeks internet)

	points := 15 - sec
	if points < 0 {
		points = 0
	}

	joueurs[Jactuel].Tours = append(joueurs[Jactuel].Tours, Reponse{
		Reponse: reponse,
		Points:  points,
	})

	TourActu2++

	if TourActu2 >= MaxTour2 {
		Jactuel++
		TourActu2 = 0
		if Jactuel >= len(joueurs) {
			http.Redirect(w, r, "/scoreboard", http.StatusSeeOther)
			return

		}
	}
	http.Redirect(w, r, "/pret", http.StatusSeeOther)

}

func pretT(w http.ResponseWriter, r *http.Request) {
	if Jactuel >= len(joueurs) {
		http.Redirect(w, r, "/scoreboard", http.StatusSeeOther)
		return
	}
	tmpl, err := template.ParseFiles("page/pret.html")
	if err != nil {
		http.Error(w, "erreur chargement", http.StatusInternalServerError)
		return
	}
	pret := struct {
		Joueur string
		Max    int
	}{
		Joueur: joueurs[Jactuel].Nom,
		Max:    MaxTour2,
	}
	tmpl.Execute(w, pret)
}

func Scoreboard2(w http.ResponseWriter, r *http.Request) {

	tmpl, err := template.ParseFiles("page/scoreboard2.html")
	if err != nil {
		http.Error(w, "erreur chargemet ", http.StatusInternalServerError)
		return
	}

	tmpl.Execute(w, joueurs)

}

func ResetP(w http.ResponseWriter, r *http.Request) {
	joueurs = []Joueur{}
	Jactuel = 0
	TourActu2 = 0

	http.Redirect(w, r, "/", http.StatusSeeOther)

}

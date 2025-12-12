package musica

import (
	"fmt"
	"html/template"
	"strconv"

	"math/rand"
	"net/http"
	"time"
)

// fonction pr lettre au hasard
var UsedLetters = map[rune]bool{}                         // variable qui mémorise les lettres déjà utilisées (Les maps en golang internet)
var rng = rand.New(rand.NewSource(time.Now().UnixNano())) // Générateur du hasard basé sur heure pr - de répetion (ligne de DelftStack)
var alphabet = []rune("ABCDEFGHIJKLMNOPQRSTUVWXYZ")       //alphabet en rune pr faciliter conversion de string vers rune, len = 26
var letterRune rune

func GetRandomLetter() rune { //la func tire une lettre aléatoire non utilisée grâce au random
	if len(UsedLetters) >= len(alphabet) { //si nbr de lettres déjà utilisées (len(UserLetters)) est sup ou égal au nbr T de lettre de l'alphabet (len(alphabet))
		UsedLetters = map[rune]bool{} //on créer une nvl table de correspondance (map) vide
	}

	var reste []rune             //création de liste des lettres restantes
	for _, l := range alphabet { //parcours toutes les L du tabl alphabet
		if !UsedLetters[l] { // si la L n'a pas été utilisée
			reste = append(reste, l) // si elle est neuve on ajoute dans la slice reste
		}
	}
	letter := reste[rng.Intn(len(reste))] // générateur de L au H func(tire un nbr entre 0 et la len(reste)-1 de stackoverflow)
	UsedLetters[letter] = true
	return letter
}

var Fintour bool = false
var Finpartie bool = false

func Test(w http.ResponseWriter, r *http.Request) { // func differente pour pas bug entre 2 appelle de func getrandomletter
	PEC = true
	SP = make(chan bool) //canal pr heure (stackoverflow)

	go func() { //goroutine pr execution courante de la func (src blog grtuit pr app le dev et le cloud)
		select { // opération envoyer ou respective via canaux (internet golangdocs)
		case <-time.After(20 * time.Second): // mdl  pris de stackoverflow (l. apres and)
			fmt.Println("Le temps est écoulé = fin de partie")
			PEC = false
			Fintour = true
			Finpartie = true
		case <-SP: //fleche pr goroutine car method
			fmt.Println("Qlq a été + vite")
			PEC = false
			Fintour = true
			Finpartie = true
		}
	}()
	letterRune = GetRandomLetter()

	tmpl := template.Must(template.ParseFiles("tmpl/struct.html")) //pr qu'il soit lu et executé
	tmpl.Execute(w, string(letterRune))                            // tmpl {{.}}

}

type Answer struct { // struct pour stocker les réps du joueur
	Artiste           string
	Album             string
	GrpMusique        string
	InstrumentMusique string
	Feat              string
}

func Category(w http.ResponseWriter, r *http.Request) {
	if Fintour {
		Fintour = false
		http.Redirect(w, r, "/point", http.StatusSeeOther)
		return
	}

	letterRune := GetRandomLetter() //appel func tirage de lettre
	Letter := string(letterRune)    // pr conversion rune->string

	tmpl, err := template.ParseFiles("tmpl/struct.html")
	if err != nil {
		http.Error(w, "Erreur de chargement", http.StatusInternalServerError)
		return
	}
	// vérif si template a pu être exécuté
	err = tmpl.Execute(w, Letter) //injection dans T {{.}}
	if err != nil {
		http.Error(w, "Erreur d'execution", http.StatusInternalServerError)
	}
}

var PEC bool = false //partieencours
var SP chan bool     //stoppartie

func TourDebut(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost { // mettre L car envoie post mais html c pas copier coller de stackoverflow internet l.16

		TourActu = 0         //sinon err la var ne revient pas a 0
		Joueurs = []Joueur{} // renitialise tout var car sinon pas pareil que autre tour mettre resulatat dnas nv dnas manche avant
		UsedLetters = map[rune]bool{}
		PEC = false
		SP = nil

		nom := r.FormValue("nom")

		Joueurs = append(Joueurs, Joueur{
			Nom: nom,
		})

		http.Redirect(w, r, "/routetest", http.StatusSeeOther) //redirection sur la route /routetest
		return
	}

	// affiche page HTML "startparty.html"
	tmpl := template.Must(template.ParseFiles("tmpl/startparty.html"))
	tmpl.Execute(w, nil)
}

func TourEnd(w http.ResponseWriter, r *http.Request) {

	r.ParseForm()

	iStr := r.FormValue("joueur")
	i, _ := strconv.Atoi(iStr)

	rep := Answer{
		Artiste:           r.FormValue("artiste"),
		Album:             r.FormValue("album"),
		GrpMusique:        r.FormValue("groupe"),
		InstrumentMusique: r.FormValue("instrument"),
		Feat:              r.FormValue("feat"),
	}

	for len(Joueurs) <= i {
		Joueurs = append(Joueurs, Joueur{})
	}

	Joueurs[i].Reponses = append(Joueurs[i].Reponses, rep)

	if !PEC {
		Fintour = true

		http.Redirect(w, r, "/fin", http.StatusSeeOther)
		return
	}

	SP <- true
	PEC = false
	Fintour = true

	http.Redirect(w, r, "/fin", http.StatusSeeOther)
}

var TourActu int = 0 //manche actuelle
var MaxTour = 4      // tourmax definit

func TourMaxAtteint() bool { //return car qlq chose en parametre
	return TourActu >= MaxTour
}

func VerifTour(w http.ResponseWriter, r *http.Request) {
	TourActu++

	if TourMaxAtteint() {
		http.Redirect(w, r, "/scoreboard", http.StatusSeeOther)
		return
	}
	http.Redirect(w, r, "/routetest", http.StatusSeeOther)
}

func TourMaxAtteintFin(w http.ResponseWriter, r *http.Request) {
	tmpl := template.Must(template.ParseFiles("tmpl/manchemax.html"))
	tmpl.Execute(w, nil)
}

type Joueur struct {
	Nom      string
	Testt    string
	Reponses []Answer
	Score    int
}

var Joueurs []Joueur
var joueur Joueur

func Scoreboard(w http.ResponseWriter, r *http.Request) {

	tmpl := template.Must(template.ParseFiles("tmpl/scoreboard.html"))
	tmpl.Execute(w, Joueurs)

}

func Point(w http.ResponseWriter, r *http.Request) {

	if r.Method == http.MethodGet {

		point := struct {
			Tour    int
			Joueurs []Joueur
		}{
			Tour:    TourActu,
			Joueurs: Joueurs,
		}

		tmpl := template.Must(template.ParseFiles("tmpl/point.html"))
		tmpl.Execute(w, point)
		return
	}

	r.ParseForm()

	categories := []string{"artiste", "album", "groupe", "instrument", "feat"}
	for i := range Joueurs {
		total := 0
		for _, cat := range categories {
			key := "score" + strconv.Itoa(i) + cat
			val := r.FormValue(key)

			if val != "" {
				pts, _ := strconv.Atoi(val)
				total += pts
			}
		}
		Joueurs[i].Score += total
	}

	/*if Finpartie {
		Finpartie = false
		http.Redirect(w, r, "/fin", http.StatusSeeOther)
		return
	}
	if TourActu >= MaxTour {
		http.Redirect(w, r, "/scoreboard", http.StatusSeeOther)
		return
	}*/

	//TourActu++
	http.Redirect(w, r, "/veriftour", http.StatusSeeOther)
}

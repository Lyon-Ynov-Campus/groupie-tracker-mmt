package musica

import (
	"fmt"
	"html/template"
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

/*func LetterPrint(w http.ResponseWriter, r *http.Request) { // handler pr obtenir L et charger le html
	letter := string(letterRune) // pr conversion rune->string
	// fmt.Println(UsedLetters)
	// vérif si html a pu être chargé
	tmpl, err := template.ParseFiles("letter.html")
	if err != nil {
		http.Error(w, "Erreur de chargement", http.StatusInternalServerError)
		return
	}
	// vérif si template a pu être exécuté
	err = tmpl.Execute(w, letter) //injection dans {{.}} de letter.html
	if err != nil {
		http.Error(w, "Erreur d'execution", http.StatusInternalServerError)
	}

}*/

func Test(w http.ResponseWriter, r *http.Request) { // func differente pour pas bug entre 2 appelle de func getrandomletter
	letterRune = GetRandomLetter()

	tmpl := template.Must(template.ParseFiles("tmpl/struct.html"))
	tmpl.Execute(w, string(letterRune))

}

type Answer struct { // Struct pour stocker les réps du joueur
	Artiste           string
	Album             string
	GrpMusique        string
	InstrumentMusique string
	Feat              string
}

func Category(w http.ResponseWriter, r *http.Request) { // Handler Category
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

var PEC bool = false // Partie En Cours
var SP chan bool     // Stop Partie

func TourDebut(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost { // mettre L car envoie post mais html c pas copier coller de stackoverflow internet l.16
		TourActu = 0 //sinon err la var ne revient pas a 0
		http.Redirect(w, r, "/routetest", http.StatusSeeOther)
		return
	}
	PEC = true
	SP = make(chan bool)

	go func() {
		select {
		case <-time.After(20 * time.Second): // mdl  pris de stackoverflow (l. apres and)
			fmt.Println("Le temps est écoulé = fin de partie")
			PEC = false
			SP <- false
		case <-SP:
			fmt.Println("Qlq a été + vite")
			PEC = false
		}
	}()

	// Affiche la page HTML "start.html"
	tmpl := template.Must(template.ParseFiles("tmpl/startparty.html"))
	tmpl.Execute(w, nil)
}

func TourEnd(w http.ResponseWriter, r *http.Request) {

	rep := Answer{
		Artiste:           r.FormValue("artiste"),
		Album:             r.FormValue("album"),
		GrpMusique:        r.FormValue("groupe"),
		InstrumentMusique: r.FormValue("instrument"),
		Feat:              r.FormValue("feat"),
	}
	var player Joueur
	player.Reponses = append(player.Reponses, rep)
	Joueurs = append(Joueurs, player)

	if !PEC { // Si le temps écoulé = refus de la validation
		http.Redirect(w, r, "/fin", http.StatusSeeOther)
		return
	}

	SP <- true
	PEC = false

	tmpl := template.Must(template.ParseFiles("tmpl/configfin.html")) //page fin de manche
	tmpl.Execute(w, nil)

}

var TourActu int = 0 //manche actuelle
var MaxTour = 4      // tourmax definit

func TourMaxAtteint() bool { //return car qlq chose en parametre
	return TourActu >= MaxTour
}

func VerifTour(w http.ResponseWriter, r *http.Request) {
	TourActu++

	if TourMaxAtteint() {
		http.Redirect(w, r, "/fin", http.StatusSeeOther)
		return
	}
	http.Redirect(w, r, "/routetest", http.StatusSeeOther)
}

func TourMaxAtteintFin(w http.ResponseWriter, r *http.Request) {
	tmpl := template.Must(template.ParseFiles("tmpl/manchemax.html"))
	tmpl.Execute(w, nil)
}

type Joueur struct {
	// Nom      string
	Testt    string
	Reponses []Answer
	// Score    int
}

var Joueurs []Joueur
var joueur Joueur

func Scoreboard(w http.ResponseWriter, r *http.Request) {

	// fmt.Println(Joueurs[0].Reponses)
	tmpl := template.Must(template.ParseFiles("tmpl/scoreboard.html"))
	tmpl.Execute(w, Joueurs)

}

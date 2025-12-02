package musica

import (
	"html/template"
	"math/rand"
	"net/http"
	"time"
)

// fonction pr lettre au hasard
var UsedLetters = map[rune]bool{}                         // variable qui mémorise les lettres déjà utilisées (Les maps en golang internet)
var rng = rand.New(rand.NewSource(time.Now().UnixNano())) // Générateur du hasard basé sur heure pr - de répetion (ligne de DelftStack)
var alphabet = []rune("ABCDEFGHIJKLMNOPQRSTUVWXYZ")       //alphabet en rune pr faciliter conversion de string vers rune, len = 26

func GetRandomLetter() rune { //la func tire une lettre aléatoire non utilisée grâce au random
	if len(UsedLetters) >= len(alphabet) { //si nbr de lettres déjà utilisées (len(UserLetters)) est sup ou égal au nbr T de lettre de l'alphabet (len(alphabet))
		UsedLetters = map[rune]bool{} //on créer une nvl table de correspondance (map) vide
	}
	//création de liste des lettres restantes
	var reste []rune             // slice vide qui contiendra toutes les L qui ont pas été utilisées
	for _, l := range alphabet { //parcours toutes les L du tabl alphabet
		if !UsedLetters[l] { // si la L n'a pas été utilisée
			reste = append(reste, l) // si elle est neuve on ajoute dans la slice reste
		}
	}
	letter := reste[rng.Intn(len(reste))] // générateur de L au H fonc(tire un nbr entre 0 et la len(reste)-1 de stackoverflow)
	UsedLetters[letter] = true
	return letter
}

// handler pr obtenir lettre et charger le html
func LetterPrint(w http.ResponseWriter, r *http.Request) {
	letterRune := GetRandomLetter()
	letter := string(letterRune) // cette ligne pr conversion rune->string

	// vérif si html a pu être chargé
	tmpl, err := template.ParseFiles("letter.html")
	if err != nil {
		http.Error(w, "Erreur de chargement", http.StatusInternalServerError)
		return
	}
	// vérif si template a pu être exécuté
	err = tmpl.Execute(w, letter) //injection dans {{.}}
	if err != nil {
		http.Error(w, "Erreur d'execution", http.StatusInternalServerError)
	}

}

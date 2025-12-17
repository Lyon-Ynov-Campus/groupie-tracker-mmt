package musica

import (
	"fmt"
	"html/template"
	"math/rand"
	"net/http"
	"strconv"
	"time"
)

type Answer struct { // struct pour stocker les réps du joueur
	Artiste           string
	Album             string
	GrpMusique        string
	InstrumentMusique string
	Feat              string
}

type PB_Joueur struct {
	Nom      string
	Testt    string
	Reponses []Answer
	Score    int
}

var pb_joueurs []PB_Joueur

//var joueur Joueur

// fonction pr lettre au hasard
var UsedLetters = map[rune]bool{}                         // variable qui mémorise les lettres déjà utilisées (Les maps en golang internet)
var rng = rand.New(rand.NewSource(time.Now().UnixNano())) // générateur du hasard basé sur heure pr - de répetion (ligne de DelftStack  a revoir )
var alphabet = []rune("ABCDEFGHIJKLMNOPQRSTUVWXYZ")       //alphabet en rune pr faciliter conversion de string vers rune, len = 26
var letterRune rune

var PEC bool = false //partieencours
var SP chan bool     //stoppartie

var TourActu int = 0 //manche actuelle
var MaxTour = 4      // tourmax definit

var Fintour bool = false
var Finpartie bool = false

var bp_replay bool

func PB_GetRandomLetter() rune { //la func tire une lettre aléatoire non utilisée grâce au random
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
func PB_First(w http.ResponseWriter, r *http.Request) {
	bp_replay = false
	// affiche page HTML "startparty.html" pr repère
	tmpl := template.Must(template.ParseFiles("PB_pages/startparty.html", "./Templates/headerTmpl.html"))
	tmpl.Execute(w, nil)
}

func PB_Game(w http.ResponseWriter, r *http.Request) { // func differente pour pas bug entre 2 appelle de func getrandomletter

	PEC = true
	SP = make(chan bool) //canal pr heure (stackoverflow)

	go func() { //goroutine pr execution courante de la func (src blog grtuit pr app le dev et le cloud)+IA
		select { // opération envoyer ou respective via canaux (internet golangdocs)
		case <-time.After(120 * time.Second): // mdl  pris de stackoverflow (l. apres and)
			fmt.Println("Le temps est écoulé = fin de partie")
			PEC = false
			Fintour = true
			Finpartie = true
		case <-SP: //fleche pr goroutine car method et pas autre
			fmt.Println("Quelqu'un a été + vite")
			PEC = false
			Fintour = true
			Finpartie = true
		}
	}()

	letterRune = PB_GetRandomLetter()
	if bp_replay {
		pb_joueurs[0].Score = 0
	}
	bp_replay = false
	//[0]a remplacer pour le websocket
	tmpl := template.Must(template.ParseFiles("PB_pages/struct.html", "./Templates/headerTmpl.html")) //pr qu'il soit lu et executé
	tmpl.Execute(w, string(letterRune))                                                               // tmpl {{.}}

}

func PB_Redirectgame(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost { // mettre L car envoie post mais html c pas copier coller de stackoverflow internet l.16

		TourActu = 0               //sinon err la var ne revient pas a 0
		pb_joueurs = []PB_Joueur{} // renitialise tout var car sinon pas pareil que autre tour mettre resulatat dnas nv dnas manche avant
		UsedLetters = map[rune]bool{}
		PEC = false

		nom := r.FormValue("nom")

		pb_joueurs = append(pb_joueurs, PB_Joueur{
			Nom: nom,
		})

		http.Redirect(w, r, "/pb_game", http.StatusSeeOther) //redirection sur la route /pb_game
		return
	}
}

func PB_Configfin(w http.ResponseWriter, r *http.Request) {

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

	for len(pb_joueurs) <= i {
		pb_joueurs = append(pb_joueurs, PB_Joueur{})
	}

	pb_joueurs[i].Reponses = append(pb_joueurs[i].Reponses, rep)

	if !PEC {
		Fintour = true

		http.Redirect(w, r, "/pb_endgame", http.StatusSeeOther)
		return
	}

	SP <- true
	PEC = false
	Fintour = true

	http.Redirect(w, r, "/pb_endgame", http.StatusSeeOther)
}

func PB_Struct(w http.ResponseWriter, r *http.Request) {
	if Fintour {
		Fintour = false
		http.Redirect(w, r, "/pb_point", http.StatusSeeOther)
		return
	}

	letterRune := PB_GetRandomLetter() //appel func tirage de lettre
	Letter := string(letterRune)       // pr conversion rune->string

	tmpl, err := template.ParseFiles("PB_pages/struct.html", "./Templates/headerTmpl.html")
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

func PB_Endgame(w http.ResponseWriter, r *http.Request) {
	tmpl := template.Must(template.ParseFiles("PB_pages/manchemax.html", "./Templates/headerTmpl.html"))
	tmpl.Execute(w, nil)
}

func PB_TourMaxAtteint() bool { //return car qlq chose en parametre
	return TourActu >= MaxTour
}

func PB_Point(w http.ResponseWriter, r *http.Request) {

	r.ParseForm()

	categories := []string{"artiste", "album", "groupe", "instrument", "feat"}
	for i := range pb_joueurs {
		total := 0
		for _, cat := range categories {
			key := "score" + strconv.Itoa(i) + cat
			val := r.FormValue(key)

			if val != "" {
				pts, _ := strconv.Atoi(val)
				total += pts
			}
		}
		pb_joueurs[i].Score += total
	}
	http.Redirect(w, r, "/pb_veriftour", http.StatusSeeOther)
}

func PB_RedirectPoint(w http.ResponseWriter, r *http.Request) {
	point := struct {
		Tour    int
		Joueurs []PB_Joueur
	}{
		Tour:    TourActu,
		Joueurs: pb_joueurs,
	}

	tmpl := template.Must(template.ParseFiles("PB_pages/point.html", "./Templates/headerTmpl.html"))
	tmpl.Execute(w, point)
}

func PB_VerifTour(w http.ResponseWriter, r *http.Request) {
	TourActu++

	if PB_TourMaxAtteint() {
		http.Redirect(w, r, "/pb_scoreboard", http.StatusSeeOther)
		return
	}
	http.Redirect(w, r, "/pb_game", http.StatusSeeOther)
}

func PB_Scoreboard(w http.ResponseWriter, r *http.Request) {
	TourActu = 0
	bp_replay = true
	tmpl := template.Must(template.ParseFiles("PB_pages/scoreboard.html", "./Templates/headerTmpl.html"))
	tmpl.Execute(w, pb_joueurs)
}

func PB_pr(c *Client, msg Message) {
	game := pbGame(c.Room) //on recup la partie associer a la room du J

	if game.Players[c.Username] == nil { //si il n'existe pas dnas la partie on le creer
		game.Players[c.Username] = &PBPlayer{
			Name:    c.Username,
			Score:   0,
			Answers: make(map[string]string),
		}
	}

	PB_sr(c.Hub, game)
}

func PB_sr(h *Hub, game *PBGame) {
	letters := "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	game.Letter = string(letters[rand.Intn(len(letters))])
	game.RoundIndex++

	h.Broadcast <- Message{ //envoi au J message de type "pb_start_round"
		Type: "pb_start_round",
		Room: game.Room, //la room
		Info: map[string]interface{}{
			"round":  game.RoundIndex, //num du round
			"letter": game.Letter,
		},
	}
}

func PB_pa(c *Client, msg Message) {
	game := pbGame(c.Room) //on recup la parite de la room

	data, ok := msg.Info.(map[string]interface{})
	if !ok {
		return
	}

	answers, ok := data["answers"].(map[string]interface{}) //recup rep envoyer par J
	if !ok {
		return
	}

	player := game.Players[c.Username] //" le J de la partie
	if player == nil {
		return
	}

	for k, v := range answers { //on enregistre chaqeu rep
		player.Answers[k] = v.(string)
	}

	player.Score += 1

	scores := []map[string]interface{}{}
	for _, p := range game.Players {
		scores = append(scores, map[string]interface{}{
			"player": p.Name,
			"score":  p.Score,
		})
	}

	c.Hub.Broadcast <- Message{
		Type: "pb_score_update",
		Room: c.Room,
		Info: map[string]interface{}{
			"scores": scores,
		},
	}

	PB_sr(c.Hub, game)
}

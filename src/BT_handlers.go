package musica

import (
	"html/template"
	"log"
	"net/http"
	"time"
)

// mettre commentaire de cahier
type Reponse struct {
	Reponse string
	Points  int
	Track   string
}

type BT_Joueur struct {
	Nom   string
	Tours []Reponse
}

var bt_joueurs []BT_Joueur
var Jactuel int = 0 //pr index comme explicat° gabriel dnas petitbac
var TourActu2 int = 0
var MaxTour2 = 4

var Timerep time.Time
var currentTrack BlindTestTrack

func BT_First(w http.ResponseWriter, r *http.Request) {

	tmpl, err := template.ParseFiles("BT_pages/pageA.html", "./Templates/headerTmpl.html")
	if err != nil {
		http.Error(w, "erreur de chargement", http.StatusInternalServerError)
		return
	}
	tmpl.Execute(w, nil)

}

func BT_Redirectgame(w http.ResponseWriter, r *http.Request) {
	if r.Method == "POST" {
		nom := r.FormValue("joueur")

		bt_joueurs = append(bt_joueurs, BT_Joueur{
			Nom:   nom,
			Tours: []Reponse{},
		})
		if len(bt_joueurs) == 1 {
			Jactuel = 0
			TourActu2 = 0
		}

		http.Redirect(w, r, "/bt_music", http.StatusSeeOther)
		return
	}
}

func BT_Getmusic(w http.ResponseWriter, r *http.Request) {

	if BT_TourMaxAtteint() {
		http.Redirect(w, r, "/bt_scoreboard", http.StatusSeeOther)
		return
	}

	Timerep = time.Now() //recopie du petitbac si jamais voir si probl comme gene de L

	track, trackErr := fetchRandomPopularTrack(r.Context())
	if trackErr != nil {
		log.Printf("failed to fetch Deezer track: %v", trackErr)
	}

	tmpl, err := template.ParseFiles("BT_pages/music.html", "./Templates/headerTmpl.html")
	if err != nil {
		http.Error(w, "erreur chargement", http.StatusInternalServerError)
		return
	}

	// to display it on the scoreboard later
	currentTrack = track

	data := struct {
		Track BlindTestTrack
		Error string
	}{
		Track: track,
	}

	if trackErr != nil {
		data.Error = "Impossible de charger une musique pour ce tour. Recharge pour réessayer."
	}

	if err := tmpl.Execute(w, data); err != nil {
		log.Printf("failed to render blindtest template: %v", err)
	}

}

func BT_Veriftour(w http.ResponseWriter, r *http.Request) {
	reponse := r.FormValue("reponse")

	Tecoule := time.Since(Timerep) //durée de rep (exemple 2 de geeksforgeeks internet)
	sec := int(Tecoule.Seconds())  //durée en nbr de sec genre 2sec donc 15-2 etc (exemple 1 de geeksforgeeks internet)

	points := 15 - sec
	if points < 0 {
		points = 0
	}

	bt_joueurs[Jactuel].Tours = append(bt_joueurs[Jactuel].Tours, Reponse{
		Reponse: reponse,
		Points:  points,
		Track:   currentTrack.Title + " — " + currentTrack.Artist,
	})

	TourActu2++

	if TourActu2 >= MaxTour2 {
		Jactuel++
		TourActu2 = 0
		if Jactuel >= len(bt_joueurs) {
			http.Redirect(w, r, "/bt_scoreboard", http.StatusSeeOther)
			return

		}
	}
	http.Redirect(w, r, "/bt_ready", http.StatusSeeOther)

}

func BT_Ready(w http.ResponseWriter, r *http.Request) {
	if Jactuel >= len(bt_joueurs) {
		http.Redirect(w, r, "/bt_scoreboard", http.StatusSeeOther)
		return
	}
	tmpl, err := template.ParseFiles("BT_pages/pret.html", "./Templates/headerTmpl.html")
	if err != nil {
		http.Error(w, "erreur chargement", http.StatusInternalServerError)
		return
	}
	pret := struct {
		Joueur string
		Max    int
	}{
		Joueur: bt_joueurs[Jactuel].Nom,
		Max:    MaxTour2,
	}
	tmpl.Execute(w, pret)
}

func BT_TourMaxAtteint() bool {
	return Jactuel >= len(bt_joueurs)
}

func BT_Scoreboard(w http.ResponseWriter, r *http.Request) {

	tmpl, err := template.New("scoreboard2.html").Funcs(template.FuncMap{
		"add": func(a, b int) int { return a + b },
	}).ParseFiles("BT_pages/scoreboard2.html", "./Templates/headerTmpl.html")
	if err != nil {
		http.Error(w, "erreur chargemet ", http.StatusInternalServerError)
		return
	}

	tmpl.Execute(w, bt_joueurs)

}

func BT_Reset(w http.ResponseWriter, r *http.Request) {
	bt_joueurs = []BT_Joueur{}
	Jactuel = 0
	TourActu2 = 0

	http.Redirect(w, r, "/bt", http.StatusSeeOther)

}
func BT_Leave(w http.ResponseWriter, r *http.Request) {
	bt_joueurs = []BT_Joueur{}
	Jactuel = 0
	TourActu2 = 0

	http.Redirect(w, r, "/chosegames", http.StatusSeeOther)

}

func BT_pr(c *Client, msg Message) { //J pret
	game := btGame(c.Room) //recup ou creer la parte BT

	if game.Players[c.Username] == nil { //si le joueur n'existe pas on l'ajoue
		game.Players[c.Username] = &BTPlayer{
			Name:  c.Username,
			Score: 0,
		}
	}

	if len(game.Players) >= 1 { //si au - un est present on lance
		BT_sr(c.Hub, game)
	}

}

func BT_sr(h *Hub, game *BTGame) { //si nbr max atteint fin du jeu
	if game.RoundIndex >= game.Config.MaxRounds {
		endBTGame(h, game)
		return
	}

	track, err := MA(game.Config.Playlist) //on recup musique aleatoir
	if err != nil {
		return
	}

	game.Current = track        //stock
	game.StartTime = time.Now() //heure
	game.RoundIndex++           //round suivant passe

	h.Broadcast <- Message{ //mess pour annoncer a tout les J que nv rounds
		Type: "bt_start_round",
		Room: game.Room,
		Info: map[string]interface{}{
			"round": game.RoundIndex,
		},
	}

	h.Broadcast <- Message{
		Type: "bt_play_song",
		Room: game.Room,
		Info: nil,
	}
}

func BT_pa(c *Client, msg Message) {
	game := btGame(c.Room) //recup la partie
	if game.Current == nil {
		return
	}

	dataMap, ok := msg.Info.(map[string]interface{}) //recup donner envoter par J
	if !ok {
		return
	}

	answer := dataMap["answer"].(string)

	TE := time.Since(game.StartTime) //condition du jeu
	sec := int(TE.Seconds())
	points := game.Config.AnswerTime - sec
	if points < 0 {
		points = 0
	}

	player := game.Players[c.Username] //ajout des points au J
	if player != nil {
		player.Score += points
	}

	c.Hub.Broadcast <- Message{ //envoie resultat de manche a tout les J
		Type: "bt_round_result",
		Room: c.Room,
		Info: map[string]interface{}{
			"player": c.Username,
			"points": points,
			"answer": answer,
		},
	}

	scores := []map[string]interface{}{} //dbl car initalise slice avec aucun elem
	for _, p := range game.Players {
		scores = append(scores, map[string]interface{}{
			"player": p.Name,
			"score":  p.Score,
		})
	}

	c.Hub.Broadcast <- Message{
		Type: "bt_score_update",
		Room: c.Room,
		Info: map[string]interface{}{
			"scores": scores,
		},
	}

	BT_sr(c.Hub, game)
}

func endBTGame(h *Hub, game *BTGame) { //marque partie terminé
	game.Finished = true

	scores := []map[string]interface{}{}
	for _, p := range game.Players {
		scores = append(scores, map[string]interface{}{
			"player": p.Name,
			"score":  p.Score,
		})
	}

	h.Broadcast <- Message{
		Type: "bt_game_over",
		Room: game.Room,
		Info: map[string]interface{}{
			"final_scores": scores,
		},
	}
}

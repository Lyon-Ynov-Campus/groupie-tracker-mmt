package musica

import (
	"log"
	"net/http"

	appconfig "musica/src/API_config"
)

const serverAddr = "127.0.0.1:8000"

type UserInfos struct {
	Username              string
	EditedUsername        string
	Email                 string
	EditedEmail           string
	Password              string
	EditedPassword        string
	ConfPassword          string
	ConfEditedPassword    string
	DeleteAccountPassword string
	Wins                  int
	GamesPlayed           int
	AccountError          string
	RoomCode              string
	CheckRoomCode         string
	Status                string
	DBid                  string
}

var userInfos UserInfos

func StartServer() {

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		loginHandler(w, r, &userInfos)
	})
	http.HandleFunc("/checklogin", func(w http.ResponseWriter, r *http.Request) {
		checkloginHandler(w, r, &userInfos)
	})
	http.HandleFunc("/register", func(w http.ResponseWriter, r *http.Request) {
		registerHandler(w, &userInfos)
	})
	http.HandleFunc("/checkregister", func(w http.ResponseWriter, r *http.Request) {
		checkregisterHandler(w, r, &userInfos)
	})
	http.HandleFunc("/logout", func(w http.ResponseWriter, r *http.Request) {
		logoutHandler(w, r, &userInfos)
	})
	http.HandleFunc("/editaccount", func(w http.ResponseWriter, r *http.Request) {
		editaccountHandler(w, r, &userInfos)
	})
	http.HandleFunc("/editusername", func(w http.ResponseWriter, r *http.Request) {
		editusernameHandler(w, r, &userInfos)
	})
	http.HandleFunc("/editemail", func(w http.ResponseWriter, r *http.Request) {
		editemailHandler(w, r, &userInfos)
	})
	http.HandleFunc("/editpassword", func(w http.ResponseWriter, r *http.Request) {
		editpasswordHandler(w, r, &userInfos)
	})
	http.HandleFunc("/deleteaccount", func(w http.ResponseWriter, r *http.Request) {
		deleteaccountHandler(w, r, &userInfos)
	})
	http.HandleFunc("/rooms", func(w http.ResponseWriter, r *http.Request) {
		roomsHandler(w, r, &userInfos)
	})
	http.HandleFunc("/createroom", func(w http.ResponseWriter, r *http.Request) {
		createroomHandler(w, r, &userInfos)
	})
	http.HandleFunc("/checkroomcode", func(w http.ResponseWriter, r *http.Request) {
		checkroomcodeHandler(w, r, &userInfos)
	})
	http.HandleFunc("/leaveroom", func(w http.ResponseWriter, r *http.Request) {
		leaveroomHandler(w, r, &userInfos)
	})
	http.HandleFunc("/deleteroom", func(w http.ResponseWriter, r *http.Request) {
		deleteroomHandler(w, r, &userInfos)
	})
	http.HandleFunc("/chosegames", func(w http.ResponseWriter, r *http.Request) {
		chosegamesHandler(w, r, &userInfos)
	})

	http.HandleFunc("/pb", PB_TourDebut)
	http.HandleFunc("/pb_configfin", PB_TourEnd)
	http.HandleFunc("/pb_routetest", PB_Test) //redirect de la route a "/" aide gabriel
	http.HandleFunc("/pb_redirectgame", PB_Redirectgame)
	http.HandleFunc("/pb_struct", PB_Category)
	http.HandleFunc("/pb_veriftour", PB_VerifTour)
	http.HandleFunc("/pb_fin", PB_TourMaxAtteintFin)
	http.HandleFunc("/pb_scoreboard", PB_Scoreboard)
	http.HandleFunc("/pb_point", PB_Point)
	http.HandleFunc("/pb_redirectpoint", PB_RedirectPoint)

	http.HandleFunc("/bt", pageA)
	http.HandleFunc("/bt_music", Getmusic)
	http.HandleFunc("/bt_redirectgame", redirectgame)
	http.HandleFunc("/bt_veriftour", Veriftour2)
	http.HandleFunc("/bt_scoreboard", Scoreboard2)
	http.HandleFunc("/bt_pret", pretT)
	http.HandleFunc("/bt_reset", ResetP)

	http.HandleFunc("/spot_login", appconfig.HandleLogin)
	http.HandleFunc("/spot_callback", appconfig.HandleCallback)
	http.HandleFunc("/spot_me", appconfig.HandleMe)

	fs := http.FileServer(http.Dir("static"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))

	log.Printf("Server listening on http://127.0.0.1:8000")
	http.ListenAndServe(serverAddr, nil)
}

package musica

import (
	"log"
	"net/http"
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

	hub := NewHub() //sinon trouve pas
	go hub.Run()

	//Handlers corps principal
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

	//Handlers PetitBac
	http.HandleFunc("/pb", PB_First)
	http.HandleFunc("/pb_game", PB_Game)
	http.HandleFunc("/pb_redirectgame", PB_Redirectgame)
	http.HandleFunc("/pb_configfin", PB_Configfin)
	http.HandleFunc("/pb_endgame", PB_Endgame)
	http.HandleFunc("/pb_struct", PB_Struct)
	http.HandleFunc("/pb_point", PB_Point)
	http.HandleFunc("/pb_redirectpoint", PB_RedirectPoint)
	http.HandleFunc("/pb_veriftour", PB_VerifTour)
	http.HandleFunc("/pb_scoreboard", PB_Scoreboard)

	//Handlers BlindTest
	http.HandleFunc("/bt", BT_First)
	http.HandleFunc("/bt_redirectgame", BT_Redirectgame)
	http.HandleFunc("/bt_music", BT_Getmusic)
	http.HandleFunc("/bt_veriftour", BT_Veriftour)
	http.HandleFunc("/bt_ready", BT_Ready)
	http.HandleFunc("/bt_scoreboard", BT_Scoreboard)
	http.HandleFunc("/bt_reset", BT_Reset)
	http.HandleFunc("/bt_leave", BT_Leave)

	//Handlers Websocket

	http.HandleFunc("/test", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "WS_pages/test.html")
	})

	http.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		ServerWS(hub, w, r)
	})

	fs := http.FileServer(http.Dir("static"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))

	log.Printf("Server listening on http://127.0.0.1:8000")
	http.ListenAndServe(serverAddr, nil)
}

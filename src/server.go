package musica

import (
	"fmt"
	"net/http"
)

type UserInfos struct {
	Username     string
	Email        string
	Password     string
	ConfPassword string
	Wins         int
	GamesPlayed  int
	VerifMDP     bool
}

var userInfos UserInfos

func StartServer() {
	userInfos.VerifMDP = true
	http.HandleFunc("/", loginHandler)
	http.HandleFunc("/register", func(w http.ResponseWriter, r *http.Request) {
		registerHandler(w, &userInfos)
	})
	http.HandleFunc("/chosegames", func(w http.ResponseWriter, r *http.Request) {
		chosegamesHandler(w, r, &userInfos)
	})
	fmt.Println("Server lancé sur http://localhost:8080")

	http.ListenAndServe(":8080", nil)
}

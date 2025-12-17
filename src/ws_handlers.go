package musica

import (
	"net/http"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{ //transfome connexion http nrml en ws c c du TP
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

func ServerWS(hub *Hub, w http.ResponseWriter, r *http.Request) { //handler appeler quzand un J tente ouvrir le ws
	conn, err := upgrader.Upgrade(w, r, nil) //trnasfoem conenxion http en ws

	if err != nil {
		return //si echoue upgrade arrete (rappel tp ws)
	}
	username := "inconnu"                                //val par def
	if cookie, err := r.Cookie("username"); err == nil { //essaie de recup un cookie username
		username = cookie.Value //recup pseudo depuis le cookie
	}

	room := r.URL.Query().Get("room") //on recup room dnas url
	if room == "" {                   //si pas on met val par def
		room = "par déf"
	}

	client := &Client{ // on creer nv J ws
		Hub:      hub,
		Conn:     conn,
		Send:     make(chan Message), //chan pr envoyer les mess au J
		Username: username,           //stock pseudo dnas client
		Room:     room,
	}

	hub.Register <- client

	go client.WritePump() //rappel dys jamais 1 tjs 2 envoi
	go client.ReadPump()  //li
}

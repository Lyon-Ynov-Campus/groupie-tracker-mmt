package musica

import (
	"fmt"
	"net/http"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

func ServerWS(hub *Hub, w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)

	if err != nil {
		return //si echoue upgrade arrete (rappel tp ws)
	}
	username := "inconnu"
	if cookie, err := r.Cookie("username"); err == nil {
		username = cookie.Value //recup pseudo depuis le C
	}

	room := r.URL.Query().Get("room")
	if room == "" {
		room = "par déf"
	}
	fmt.Println("connexion WebSockte :", username, "dans la room", room)

	client := &Client{
		Hub:      hub,
		Conn:     conn,
		Send:     make(chan Message),
		Username: username, //stock pseudo dnas client
		Room:     room,
	}

	hub.Register <- client

	go client.WritePump() //rappel dys jamais 1 tjs 2
	go client.ReadPump()
}

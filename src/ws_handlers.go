package musica

import (
	"fmt"
	"net/http"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true // à sécuriser plus tard (autorise T connexion veant de n'importe ou )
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
	fmt.Println("connexion WebSockte de :", username)

	client := &Client{
		Hub:      hub,
		Conn:     conn,
		Send:     make(chan []byte),
		Username: username, //stock pseudo dnas client
	}

	hub.Register <- client

	go client.WritePump() //rappel dys jamais 1 tjs 2
	go client.ReadPump()
}

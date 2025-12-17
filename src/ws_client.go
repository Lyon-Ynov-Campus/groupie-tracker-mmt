package musica

import (
	"encoding/json"

	"github.com/gorilla/websocket"
)

type Client struct { //C qui repsrente J connecter pointeur ppour tirer l'info
	Hub      *Hub
	Conn     *websocket.Conn
	Send     chan Message
	Username string
	Room     string
}

func (c *Client) ReadPump() { //li mess envoyer par J
	defer func() {
		c.Hub.Unregister <- c //retire lient du hub si se déconnecte (copie colle de tp)
		c.Conn.Close()        //et ferme la connexion ws
	}()

	for {
		_, mb, err := c.Conn.ReadMessage() //donner envoyer client(src stackoverflow 2eme if ligne)
		if err != nil {
			break
		}

		var msg Message
		if err := json.Unmarshal(mb, &msg); err != nil { //converit json recu en struct mess
			continue
		}

		msg.Room = c.Room //force avec le = la room du mess a etre celle du client

		switch msg.Type { //regarde le type du mss pour savoir quoi faire

		case "bt_player_ready": //debut pr BT
			BT_pr(c, msg)

		case "bt_player_answer":
			BT_pa(c, msg)

		case "pb_pr": //debut pr PB
			PB_pr(c, msg)

		case "pb_pa":
			PB_pa(c, msg)

		default:

			c.Hub.Broadcast <- msg //envpei mess a toute la room
		}
	}
}

func (c *Client) WritePump() {
	defer c.Conn.Close() //ferme connexion qdla func se termine pr secur

	for {
		msg, ok := <-c.Send //att mess dnas canal send
		if !ok {
			c.Conn.WriteMessage(websocket.CloseMessage, []byte{})
			return //si canal fermer on arrete et envoie mess de fermeture ws ligne du TP refaite
		}
		jsonMsg, _ := json.Marshal(msg)                     //conversion le mess en json
		c.Conn.WriteMessage(websocket.TextMessage, jsonMsg) //et l'envoi au navig
	}
}

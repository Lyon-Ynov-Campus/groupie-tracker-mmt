package musica

import (
	"encoding/json"

	"github.com/gorilla/websocket"
)

type Client struct {
	Hub      *Hub
	Conn     *websocket.Conn
	Send     chan Message
	Username string
	Room     string
}

func (c *Client) ReadPump() {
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
		if err := json.Unmarshal(mb, &msg); err != nil {
			continue
		}

		msg.Room = c.Room

		switch msg.Type {

		case "bt_player_ready":
			BT_pr(c, msg)

		case "bt_player_answer":
			BT_pa(c, msg)

		default:

			c.Hub.Broadcast <- msg
		}
	}
}

func (c *Client) WritePump() {
	defer c.Conn.Close() //ferme connexion qdla func se termine pr secur

	for {
		msg, ok := <-c.Send
		if !ok {
			c.Conn.WriteMessage(websocket.CloseMessage, []byte{})
			return //si canal fermer on arrete
		}
		jsonMsg, _ := json.Marshal(msg)
		c.Conn.WriteMessage(websocket.TextMessage, jsonMsg)
	}
}

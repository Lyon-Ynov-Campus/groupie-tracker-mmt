package musica

import (
	"github.com/gorilla/websocket"
)

type Client struct {
	Hub      *Hub
	Conn     *websocket.Conn
	Send     chan []byte
	Username string
}

func (c *Client) ReadPump() {
	defer func() {
		c.Hub.Unregister <- c //retire lient du hub si se déconnecte (copie colle de tp)
		c.Conn.Close()        //et ferme la connexion ws
	}()

	for {
		_, message, err := c.Conn.ReadMessage()
		if err != nil {
			break //si client ferme connexion le break fait sortir de la bcl
		}
		message = []byte(c.Username + ": " + string(message))
		c.Hub.Broadcast <- message //envoie du mess au hub pr diffusion a T le monde

	}

}

func (c *Client) WritePump() {
	defer c.Conn.Close() //ferme connexion qdla func se termine pr secur

	for {
		message, ok := <-c.Send
		if !ok {
			c.Conn.WriteMessage(websocket.CloseMessage, []byte{})
			return //si canal fermer on arrete
		}
		c.Conn.WriteMessage(websocket.TextMessage, message)
	}
}

package musica

type Hub struct {
	Rooms      map[string]*Room
	Register   chan *Client //C pr ajouter un client
	Unregister chan *Client //C pr retirner un cliet n
	Broadcast  chan Message //C pr diffusion message a T
}

func NewHub() *Hub {
	return &Hub{
		Rooms:      make(map[string]*Room),
		Register:   make(chan *Client),
		Unregister: make(chan *Client),
		Broadcast:  make(chan Message),
	}
}

func (h *Hub) Run() {
	for {
		select {

		case client := <-h.Register:
			room := client.Room
			if _, ok := h.Rooms[room]; !ok {
				h.Rooms[room] = NewRoom(room)
			}
			h.Rooms[room].Clients[client] = true

		case client := <-h.Unregister:
			room := client.Room
			if r, ok := h.Rooms[room]; ok {
				delete(r.Clients, client)
				close(client.Send)
			}

		case msg := <-h.Broadcast:
			if room, ok := h.Rooms[msg.Room]; ok {
				room.Broadcast(msg)
			}
		}
	}
}

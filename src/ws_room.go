package musica

type Room struct {
	Code    string
	Clients map[*Client]bool
}

func NewRoom(code string) *Room {
	return &Room{
		Code:    code,
		Clients: make(map[*Client]bool),
	}
}

func (r *Room) Broadcast(msg Message) {
	for client := range r.Clients {
		select {
		case client.Send <- msg:
		default:
			close(client.Send)
			delete(r.Clients, client)
		}
	}
}

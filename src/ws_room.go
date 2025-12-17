package musica

type Room struct { //salle de j qui contien t
	Code    string           //le code de la salle
	Clients map[*Client]bool //et la liste des J connecter dnas la S
}

func NewRoom(code string) *Room { //nvl room avec code donné
	return &Room{
		Code:    code,                   //stock de code
		Clients: make(map[*Client]bool), //initialise la map du client
	}
}

func (r *Room) Broadcast(msg Message) { //envoi mess a tout les client de la room
	for client := range r.Clients {
		select {
		case client.Send <- msg: //si clietn recoit le mess on envoie dnas le channel send
		default: //inverse ensuiter on ferme
			close(client.Send)
			delete(r.Clients, client)
		}
	}
}

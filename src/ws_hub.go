package musica

type Hub struct { //cnetre du systeme ws gere room ajoute et retire client et diffuse mess
	Rooms      map[string]*Room //room existants indexer par leur code
	Register   chan *Client     //C pr ajouter un client
	Unregister chan *Client     //C pr retirner un cliet n
	Broadcast  chan Message     //C pr diffusion message a T
}

func NewHub() *Hub { //hub vide pr debut du lancemnt du server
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
		//quand J connecte
		case client := <-h.Register:
			room := client.Room              //recup la room demander par le J
			if _, ok := h.Rooms[room]; !ok { //si pas on la creer
				h.Rooms[room] = NewRoom(room)
			}
			h.Rooms[room].Clients[client] = true // ajoute le J dans la room

			//quand J deconnecte
		case client := <-h.Unregister:
			room := client.Room //recup la room du J
			if r, ok := h.Rooms[room]; ok {
				delete(r.Clients, client) //retire J de la room
				close(client.Send)        //et ferme le canal d'envoi car "send" de stackoverflow internet
			}
			//mess diffusé
		case msg := <-h.Broadcast:
			if room, ok := h.Rooms[msg.Room]; ok { //envoi des message a tout les J de la room
				room.Broadcast(msg)
			}
		}
	}
}

package musica

type Message struct { //mess echangé via le ws
	Type string      `json:"type"` //renvoi mess format json et le type entre ""
	Room string      `json:"room,omitempty"`
	Info interface{} `json:"data,omitempty"`
}

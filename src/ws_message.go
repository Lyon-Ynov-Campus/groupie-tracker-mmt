package musica

type Message struct {
	Type string      `json:"type"`
	Room string      `json:"room,omitempty"`
	Info interface{} `json:"data,omitempty"`
}

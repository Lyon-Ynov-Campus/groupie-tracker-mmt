package musica

import "time"

type BTConfig struct {
	Playlist   string `json:"playlist"`
	MaxRounds  int    `json:"max_rounds"`
	AnswerTime int    `json:"answer_time"` // en sec
}

type BTPlayer struct {
	Name  string
	Score int
}

type BTTrack struct {
	ID     string
	Title  string
	Artist string
	URL    string // URL deezer
}

type BTGame struct {
	Room       string
	Config     BTConfig
	Players    map[string]*BTPlayer
	RoundIndex int
	Current    *BTTrack
	StartTime  time.Time
	Finished   bool
}

var btGames = make(map[string]*BTGame)

func GetOrCreateBTGame(room string) *BTGame {
	game, ok := btGames[room]
	if !ok {
		game = &BTGame{
			Room:    room,
			Players: make(map[string]*BTPlayer),
		}
		btGames[room] = game
	}
	return game
}

func MA(playlist string) (*BTTrack, error) {
	//mettre api
	return &BTTrack{
		ID:     "fake-id",
		Title:  "Fake Song",
		Artist: "Fake Artist",
		URL:    "",
	}, nil
}

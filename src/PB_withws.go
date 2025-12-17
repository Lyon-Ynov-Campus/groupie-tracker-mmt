package musica

type PBPlayer struct { //J du PB
	Name    string
	Score   int
	Answers map[string]string
}

type PBGame struct { //partie du PB
	Room       string
	Players    map[string]*PBPlayer
	RoundIndex int
	Letter     string
	Finished   bool
}

var PB_Games = make(map[string]*PBGame) //partie du PB en coris indexer par room

func pbGame(room string) *PBGame {
	if g, ok := PB_Games[room]; ok { //si parti exsire deja pr cette room on la renvoi
		return g
	}
	g := &PBGame{ //sinon on creer une nvl partie
		Room:    room,
		Players: make(map[string]*PBPlayer),
	}
	PB_Games[room] = g //on l'enregise
	return g           //et on renvoi
}

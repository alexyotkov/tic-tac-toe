package protocol

type PositionMessage struct {
	Position int `json:"position"`
}

type PlayerMessage struct {
	Type     string `json:"type"`
	Symbol   string `json:"symbol"`
	Position int    `json:"position"`
}

type GameStateUpdateMessage struct {
	Board   [9]string `json:"board"`
	Turn    string    `json:"turn"`
	Message string    `json:"message"`
}

type PlayerStats struct {
	PlayerID string
	Wins     int
	Losses   int
	Draws    int
}

type MatchRecord struct {
	MatchID    string
	PlayerX    string
	PlayerO    string
	BoardState string
	Turn       string
	Status     string
}

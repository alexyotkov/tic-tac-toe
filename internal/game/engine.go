package game

import (
	"fmt"
)

const (
	StatusOngoing GameStatus = "ONGOING"
	StatusWin     GameStatus = "WIN"
	StatusDraw    GameStatus = "DRAW"
)

type GameState struct {
	board Board
	turn  string
}

type GameStatus string

func NewGameState() *GameState {
	board := NewBoard()
	turn := "X"
	return &GameState{
		board: board,
		turn:  turn,
	}
}

func (g *GameState) Board() Board {
	return g.board
}

func (g *GameState) Turn() string {
	return g.turn
}

func (g *GameState) MakeMove(symbol string, position int) (GameStatus, error) {
	if g.turn != symbol {
		return StatusOngoing, fmt.Errorf("invalid move: not your turn")
	}

	err := g.board.putSymbol(symbol, position)
	if err != nil {
		return StatusOngoing, fmt.Errorf("error while trying to put symbol: %w", err)
	}

	status := g.evaluateBoardStatus()
	if status == StatusOngoing {
		g.updateTurn()
	}

	return status, nil
}

func (g *GameState) updateTurn() {
	if g.turn == "X" {
		g.turn = "O"
	} else {
		g.turn = "X"
	}
}

func (g *GameState) evaluateBoardStatus() GameStatus {
	winConditions := [8][3]int{
		{0, 1, 2}, {3, 4, 5}, {6, 7, 8},
		{0, 4, 8}, {2, 4, 6}, {0, 3, 6},
		{1, 4, 7}, {2, 5, 8},
	}
	currSymbol := g.turn
	for _, winCondition := range winConditions {
		isWin := true
		for _, idx := range winCondition {
			isWin = isWin && (g.board[idx] == currSymbol)
		}
		if isWin {
			return StatusWin
		}
	}
	isDraw := true
	for _, boardSpace := range g.board {
		if boardSpace == " " {
			isDraw = false
		}
	}
	if isDraw {
		return StatusDraw
	}
	return StatusOngoing
}

package protocol

import (
	"encoding/json"
	"fmt"

	"github.com/alexyotkov/tic-tac-toe/internal/game"
)

func BuildMatchRecord(matchID, playerX, playerO string, gameState game.GameState, status string) (*MatchRecord, error) {
	boardState, err := json.Marshal(gameState.Board())
	if err != nil {
		return nil, fmt.Errorf("failed to build match record: %w", err)
	}
	return &MatchRecord{
		MatchID:    matchID,
		PlayerX:    playerX,
		PlayerO:    playerO,
		BoardState: string(boardState),
		Turn:       gameState.Turn(),
		Status:     status,
	}, nil
}

func BuildGameStateUpdate(board game.Board, turn string, message string) GameStateUpdateMessage {
	return GameStateUpdateMessage{
		Board:   board,
		Turn:    turn,
		Message: message,
	}
}

func BuildPlayerMessage(msgType string, symbol string, position int) PlayerMessage {
	return PlayerMessage{
		Type:     msgType,
		Symbol:   symbol,
		Position: position,
	}
}

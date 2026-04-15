package controller

import (
	"fmt"
	"log"
	"sync"

	"github.com/alexyotkov/tic-tac-toe/internal/game"
	"github.com/alexyotkov/tic-tac-toe/internal/protocol"
)

const (
	StatusOngoing  string = "ONGOING"
	StatusFinished string = "FINISHED"
	DisconnectType string = "DISCONNECT"
	MoveType       string = "MOVE"
	SymbolX        string = "X"
	SymbolO        string = "O"
)

type Player interface {
	ID() string
	Symbol() string
	SendUpdate(msg protocol.GameStateUpdateMessage)
	StartReading(moveChannel chan<- protocol.PlayerMessage)
	Close()
}

type MatchController struct {
	playerX     Player
	playerO     Player
	moveChannel chan protocol.PlayerMessage
	gameStore   GameStore
	matchID     string
	wg          sync.WaitGroup
}

type GameStore interface {
	CreatePlayer(playerID string) error
	GetPlayerStats(playerID string) (*protocol.PlayerStats, error)
	UpdatePlayerStats(winnerID, loserID string, isDraw bool) error

	SaveMatchState(matchRecord *protocol.MatchRecord) error
	LoadMatchState(matchID string) (*protocol.MatchRecord, error)
}

func NewMatchController(playerX, playerO Player, matchID string, gameStore GameStore) *MatchController {
	return &MatchController{
		playerX:     playerX,
		playerO:     playerO,
		moveChannel: make(chan protocol.PlayerMessage, 2),
		gameStore:   gameStore,
		matchID:     matchID,
	}
}

func (c *MatchController) processMoves(gameState *game.GameState, moveChannel <-chan protocol.PlayerMessage) {
	defer c.closePlayerConnections()
	for playerMove := range moveChannel {
		if playerMove.Type == DisconnectType {
			c.handleDisconnectedClient(playerMove, *gameState)
			return
		}

		status, err := gameState.MakeMove(playerMove.Symbol, playerMove.Position)

		if err != nil {
			errorMsg := fmt.Sprintf("Error updating game state: %s", err)
			gameUpdate := protocol.BuildGameStateUpdate(gameState.Board(), playerMove.Symbol, errorMsg)
			log.Println(errorMsg)
			c.getPlayer(playerMove.Symbol).SendUpdate(gameUpdate)
			continue
		}

		switch status {
		case game.StatusDraw:
			drawMessage := "Game Over! It is a Draw!"
			c.handleMutualGameUpdate(*gameState, playerMove.Symbol, drawMessage, StatusFinished)

			c.gameStore.UpdatePlayerStats(c.getPlayer(SymbolX).ID(), c.getPlayer(SymbolO).ID(), true)

			return
		case game.StatusWin:
			winMessage := fmt.Sprintf("Game Over! %s Won!", playerMove.Symbol)
			c.handleMutualGameUpdate(*gameState, playerMove.Symbol, winMessage, StatusFinished)

			winnerSymbol := playerMove.Symbol
			loserSymbol := getOpposingSymbol(winnerSymbol)
			c.gameStore.UpdatePlayerStats(c.getPlayer(winnerSymbol).ID(), c.getPlayer(loserSymbol).ID(), false)

			return
		default:

			c.handleSeparateGameUpdate(*gameState, playerMove.Symbol, StatusOngoing)
		}
	}
}

func (c *MatchController) StartGame() {
	c.wg.Add(1)
	go func() {
		defer c.wg.Done()
		c.getPlayer(SymbolX).StartReading(c.moveChannel)
	}()
	c.wg.Add(1)
	go func() {
		defer c.wg.Done()
		c.getPlayer(SymbolO).StartReading(c.moveChannel)
	}()
	go func() {
		c.wg.Wait()
		close(c.moveChannel)
	}()
	gameState := game.NewGameState()
	c.gameStore.CreatePlayer(c.getPlayer(SymbolX).ID())
	c.gameStore.CreatePlayer(c.getPlayer(SymbolO).ID())
	matchRecord, err := protocol.BuildMatchRecord(c.matchID, c.getPlayer(SymbolX).ID(), c.getPlayer(SymbolO).ID(), *gameState, StatusOngoing)
	if err != nil {
		log.Printf("Error creating match record: %s", err)
	}

	c.gameStore.SaveMatchState(matchRecord)
	go c.processMoves(gameState, c.moveChannel)
	symbolXMsg := "Your symbol is X! The first turn is yours. Please type the position where you wish to place X (0-8)."
	startGameMsgX := protocol.BuildGameStateUpdate(gameState.Board(), SymbolX, symbolXMsg)

	symbolOMsg := "Your symbol is O! Wait for X to place first."
	startGameMsgO := protocol.BuildGameStateUpdate(gameState.Board(), SymbolO, symbolOMsg)
	c.getPlayer(SymbolX).SendUpdate(startGameMsgX)
	c.getPlayer(SymbolO).SendUpdate(startGameMsgO)
}

func getOpposingSymbol(symbol string) string {
	if symbol == SymbolX {
		return SymbolO
	}
	return SymbolX
}

func (c *MatchController) handleMutualGameUpdate(gameState game.GameState, symbol string, message string, status string) {
	gameUpdate := protocol.BuildGameStateUpdate(gameState.Board(), symbol, message)
	c.getPlayer(SymbolX).SendUpdate(gameUpdate)
	c.getPlayer(SymbolO).SendUpdate(gameUpdate)

	matchRecord, err := protocol.BuildMatchRecord(c.matchID, c.getPlayer(SymbolX).ID(), c.getPlayer(SymbolO).ID(), gameState, status)
	if err != nil {
		log.Printf("Error creating match record: %s", err)
	}

	c.gameStore.SaveMatchState(matchRecord)
}

func (c *MatchController) handleSeparateGameUpdate(gameState game.GameState, symbol string, status string) {
	var turnMsgX, turnMsgO string
	if symbol == SymbolX {
		turnMsgX = "You finished your turn. It is now O's turn to place."
		turnMsgO = "It is now your turn to place a symbol. Please type the position where you wish to place O (0-8)."
	} else {
		turnMsgX = "It is now your turn to place a symbol. Please type the position where you wish to place X (0-8)."
		turnMsgO = "You finished your turn. It is now X's turn to place."
	}
	gameUpdateX := protocol.BuildGameStateUpdate(gameState.Board(), symbol, turnMsgX)
	gameUpdateO := protocol.BuildGameStateUpdate(gameState.Board(), symbol, turnMsgO)
	c.getPlayer(SymbolX).SendUpdate(gameUpdateX)
	c.getPlayer(SymbolO).SendUpdate(gameUpdateO)

	matchRecord, err := protocol.BuildMatchRecord(c.matchID, c.getPlayer(SymbolX).ID(), c.getPlayer(SymbolO).ID(), gameState, status)
	if err != nil {
		log.Printf("Error creating match record: %s", err)
	}

	c.gameStore.SaveMatchState(matchRecord)
}

func (c *MatchController) handleDisconnectedClient(disconnectedMove protocol.PlayerMessage, gameState game.GameState) {
	disconnectedSymbol := disconnectedMove.Symbol
	winnerSymbol := getOpposingSymbol(disconnectedSymbol)

	disconnectMsg := "Opponent disconnected. You win by default!"
	gameUpdate := protocol.BuildGameStateUpdate(gameState.Board(), winnerSymbol, disconnectMsg)

	c.getPlayer(winnerSymbol).SendUpdate(gameUpdate)

	c.gameStore.UpdatePlayerStats(c.getPlayer(winnerSymbol).ID(), c.getPlayer(disconnectedSymbol).ID(), false)

	matchRecord, err := protocol.BuildMatchRecord(c.matchID, c.getPlayer(SymbolX).ID(), c.getPlayer(SymbolO).ID(), gameState, StatusFinished)
	if err == nil {
		c.gameStore.SaveMatchState(matchRecord)
	}
}

func (c *MatchController) getPlayer(symbol string) Player {
	if symbol == SymbolX {
		return c.playerX
	}
	return c.playerO
}

func (c *MatchController) closePlayerConnections() {
	c.playerX.Close()
	c.playerO.Close()
}

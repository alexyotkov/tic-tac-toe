package network

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net"

	"github.com/alexyotkov/tic-tac-toe/internal/protocol"
)

const (
	DisconnectType string = "DISCONNECT"
	MoveType       string = "MOVE"
)

type TCPClient struct {
	conn        net.Conn
	playerID    string
	symbol      string
	encoder     *json.Encoder
	sendChannel chan protocol.GameStateUpdateMessage
}

func NewTCPClient(conn net.Conn, playerID, symbol string) *TCPClient {
	return &TCPClient{
		conn:        conn,
		playerID:    playerID,
		symbol:      symbol,
		encoder:     json.NewEncoder(conn),
		sendChannel: make(chan protocol.GameStateUpdateMessage),
	}
}

func (c *TCPClient) ID() string {
	return c.playerID
}

func (c *TCPClient) Symbol() string {
	return c.symbol
}

func (c *TCPClient) StartReading(moveChannel chan<- protocol.PlayerMessage) {
	decoder := json.NewDecoder(c.conn)
	for {
		var moveMsg protocol.PositionMessage

		if err := decoder.Decode(&moveMsg); err != nil {
			if errors.Is(err, io.EOF) || errors.Is(err, net.ErrClosed) {
				log.Printf("Client %s disconnected.", c.symbol)
			} else {
				log.Printf("Client %s read error: %s", c.symbol, err)
			}

			moveChannel <- protocol.BuildPlayerMessage(DisconnectType, c.symbol, -1)
			return
		}

		moveChannel <- protocol.BuildPlayerMessage(MoveType, c.symbol, moveMsg.Position)
	}
}

func (c *TCPClient) SendUpdate(msg protocol.GameStateUpdateMessage) {
	err := c.encoder.Encode(msg)
	if err != nil {
		log.Printf("Error ocurred while trying to send message to client (%s): %s", c.symbol, err)
	}
}

func (c *TCPClient) Close() {
	c.conn.Close()
}

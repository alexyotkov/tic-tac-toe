package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"strconv"

	"github.com/alexyotkov/tic-tac-toe/internal/game"
	"github.com/alexyotkov/tic-tac-toe/internal/protocol"
)

func main() {
	conn, err := net.Dial("tcp", ":8080")
	if err != nil {
		fmt.Printf("Error trying to connect to game server: %s", err)
	}
	fmt.Println("Waiting for an opponent...")

	go receiveServerUpdates(conn)

	encoder := json.NewEncoder(conn)
	scanner := bufio.NewScanner(os.Stdin)

	for scanner.Scan() {
		val, err := strconv.Atoi(scanner.Text())
		if err != nil {
			fmt.Println("Invalid input, please enter a number from 0 to 8.")
			continue
		}
		placementPosition := protocol.PositionMessage{Position: val}
		encoder.Encode(placementPosition)
	}
}

func receiveServerUpdates(conn net.Conn) {
	defer conn.Close()
	defer os.Exit(0)
	decoder := json.NewDecoder(conn)
	for {
		var serverMsg protocol.GameStateUpdateMessage
		if err := decoder.Decode(&serverMsg); err != nil {
			fmt.Println("Closing connection.")
			return
		}
		fmt.Print("\033[H\033[2J")

		formattedBoard := game.GetFormattedBoard(serverMsg.Board)
		fmt.Println(formattedBoard)
		fmt.Println(serverMsg.Message)
	}
}

package matchmaking

import (
	"context"
	"fmt"
	"log"
	"math/rand/v2"
	"net"

	"github.com/alexyotkov/tic-tac-toe/internal/controller"
	"github.com/alexyotkov/tic-tac-toe/internal/network"
	"github.com/google/uuid"
)

func ProcessQueue(ctx context.Context, queue <-chan net.Conn, store controller.GameStore) {
	for {
		select {
		case <-ctx.Done():
			log.Println("Shutting down matchmaking queue.")
			return
		case playerConn1 := <-queue:
			select {
			case <-ctx.Done():
				playerConn1.Close()
				return
			case playerConn2 := <-queue:
				sym1, sym2 := assignSymbols()
				id1, id2 := generateIDWithPrefix("player"), generateIDWithPrefix("player")

				client1 := network.NewTCPClient(playerConn1, id1, sym1)
				client2 := network.NewTCPClient(playerConn2, id2, sym2)
				playerX, playerO := getPlayersCorrectOrder(sym1, client1, client2)

				matchID := generateIDWithPrefix("match")
				match := controller.NewMatchController(playerX, playerO, matchID, store)
				match.StartGame()
			}
		}

	}
}

func assignSymbols() (string, string) {
	if rand.IntN(2) == 0 {
		return "X", "O"
	}
	return "O", "X"
}

func getPlayersCorrectOrder(sym1 string, client1, client2 *network.TCPClient) (*network.TCPClient, *network.TCPClient) {
	if sym1 == "X" {
		return client1, client2
	}
	return client2, client1

}

func generateIDWithPrefix(prefix string) string {
	return fmt.Sprintf("%s_%s", prefix, uuid.New())
}

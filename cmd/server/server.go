package main

import (
	"context"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"

	"github.com/alexyotkov/tic-tac-toe/internal/matchmaking"
	"github.com/alexyotkov/tic-tac-toe/internal/network"
	"github.com/alexyotkov/tic-tac-toe/internal/storage"
)

func main() {
	matchmakingQueue := make(chan net.Conn, 100)
	sqliteStore, err := storage.NewSQLiteStore("./tictactoe.db")
	if err != nil {
		log.Fatal("Error creating sqlite db pool.")
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go matchmaking.ProcessQueue(ctx, matchmakingQueue, sqliteStore)

	network.StartTCPServer(ctx, matchmakingQueue)
}

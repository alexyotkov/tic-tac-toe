package network

import (
	"context"
	"errors"
	"log"
	"net"
)

func StartTCPServer(ctx context.Context, queue chan<- net.Conn) {
	listener, err := net.Listen("tcp", ":8080")

	if err != nil {
		log.Fatal("Error while listening: ", err)
	}

	go func() {
		<-ctx.Done()
		log.Println("Shutdown signal received. Closing the listener...")
		close(queue)
		listener.Close()
	}()

	for {
		conn, err := listener.Accept()
		if err != nil {
			if errors.Is(err, net.ErrClosed) {
				log.Println("Listener safely closed.")
				return
			}
			log.Printf("Error accepting conn: %s", err)
			continue
		}
		select {
		case queue <- conn:
		case <-ctx.Done():
			conn.Close()
			return
		}
	}
}

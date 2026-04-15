## Project Setup

### Clone the repository
```
git clone https://github.com/alexyotkov/tic-tac-toe.git
cd tic-tac-toe
go mod download
```

### Build the Server and Client binaries

```
go build cmd/server/server.go
go build cmd/client/client.go
```

### Run the Server first
```
./server
.\server.exe (for Windows)
```

### Run at least 2 Clients in separate terminals to get into a game of Tic Tac Toe
```
./client
.\client.exe
```
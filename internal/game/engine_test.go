package game

import (
	"testing"
)

func TestNewGameState(t *testing.T) {
	g := NewGameState()

	if g.Turn() != "X" {
		t.Errorf("expected initial turn to be 'X', got '%s'", g.Turn())
	}

	for i, space := range g.Board() {
		if space != " " && space != "" {
			t.Errorf("expected empty board at position %d, got '%s'", i, space)
		}
	}
}

func TestMakeMove(t *testing.T) {
	tests := []struct {
		name           string
		setupGameState func() *GameState
		symbol         string
		position       int
		expectedStatus GameStatus
		expectError    bool
	}{
		{
			name: "Valid initial move",
			setupGameState: func() *GameState {
				return NewGameState()
			},
			symbol:         "X",
			position:       0,
			expectedStatus: StatusOngoing,
			expectError:    false,
		},
		{
			name: "Position outside board boundaries",
			setupGameState: func() *GameState {
				return NewGameState()
			},
			symbol:         "X",
			position:       10,
			expectedStatus: StatusOngoing,
			expectError:    false,
		},
		{
			name: "Invalid move: Wrong turn",
			setupGameState: func() *GameState {
				return NewGameState()
			},
			symbol:         "O",
			position:       0,
			expectedStatus: StatusOngoing,
			expectError:    true,
		},
		{
			name: "Horizontal Win Row 2",
			setupGameState: func() *GameState {
				g := NewGameState()
				g.board = Board{
					"X", "O", "X",
					"O", "O", " ",
					" ", "X", " "}
				g.turn = "O"
				return g
			},
			symbol:         "O",
			position:       5,
			expectedStatus: StatusWin,
			expectError:    false,
		},
		{
			name: "Diagonal Win",
			setupGameState: func() *GameState {
				g := NewGameState()
				g.board = Board{
					"X", "O", " ",
					"O", "X", " ",
					" ", " ", " "}
				g.turn = "X"
				return g
			},
			symbol:         "X",
			position:       8,
			expectedStatus: StatusWin,
			expectError:    false,
		},
		{
			name: "Vertical Win Col 3",
			setupGameState: func() *GameState {
				g := NewGameState()
				g.board = Board{
					"O", "X", " ",
					"O", " ", "X",
					" ", "O", "X"}
				g.turn = "X"
				return g
			},
			symbol:         "X",
			position:       2,
			expectedStatus: StatusWin,
			expectError:    false,
		},
		{
			name: "Draw condition",
			setupGameState: func() *GameState {
				g := NewGameState()
				g.board = Board{
					"X", "O", "X",
					"X", "O", "O",
					"O", "X", " "}
				g.turn = "X"
				return g
			},
			symbol:         "X",
			position:       8,
			expectedStatus: StatusDraw,
			expectError:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := tt.setupGameState()
			status, err := g.MakeMove(tt.symbol, tt.position)

			if (err != nil) && !tt.expectError {
				t.Errorf("MakeMove() error = %v, expectError %v", err, tt.expectError)
			}

			if status != tt.expectedStatus {
				t.Errorf("MakeMove() status = %v, expected %v", status, tt.expectedStatus)
			}

			if status == StatusOngoing && err == nil && g.Turn() == tt.symbol {
				t.Errorf("MakeMove() failed to update turn after valid ongoing move")
			}
		})
	}
}

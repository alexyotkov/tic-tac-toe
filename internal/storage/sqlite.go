package storage

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/alexyotkov/tic-tac-toe/internal/protocol"
	_ "modernc.org/sqlite"
)

type SQLiteStore struct {
	db *sql.DB
}

func NewSQLiteStore(dbPath string) (*SQLiteStore, error) {
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("can't open sqlite connection: %w", err)
	}
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("can't ping sqlite: %w", err)
	}
	store := &SQLiteStore{db}

	if err := store.runMigrations(); err != nil {
		return nil, fmt.Errorf("failed to run migrations: %w", err)
	}
	return store, nil
}

func (s *SQLiteStore) runMigrations() error {
	query := `
		CREATE TABLE IF NOT EXISTS players (
			id TEXT PRIMARY KEY,
			wins INTEGER DEFAULT 0,
			losses INTEGER DEFAULT 0,
			draws INTEGER DEFAULT 0
		);
		CREATE TABLE IF NOT EXISTS matches (
			id TEXT PRIMARY KEY,
			player_x TEXT,
			player_o TEXT,
			board_state TEXT, 
			current_turn TEXT,
			status TEXT,
			FOREIGN KEY(player_x) REFERENCES players(id),
			FOREIGN KEY(player_o) REFERENCES players(id)
		);
    `

	_, err := s.db.Exec(query)
	return err
}

func (s *SQLiteStore) CreatePlayer(playerID string) error {
	query := `
		INSERT INTO players(id)
		VALUES(?)	
	`
	_, err := s.db.Exec(query, playerID)

	if err != nil {
		return fmt.Errorf("error creating new player: %w", err)
	}
	return nil
}

func (s *SQLiteStore) GetPlayerStats(playerID string) (*protocol.PlayerStats, error) {
	query := "SELECT * FROM players WHERE id = ?"
	var playerStats protocol.PlayerStats
	row := s.db.QueryRow(query, playerID)

	err := row.Scan(&playerStats.PlayerID, &playerStats.Wins, &playerStats.Losses, &playerStats.Draws)

	if err != nil {
		return nil, err
	}
	return &playerStats, nil
}

func (s *SQLiteStore) UpdatePlayerStats(winnerID, loserID string, isDraw bool) error {
	tx, err := s.db.BeginTx(context.Background(), nil)
	if err != nil {
		return fmt.Errorf("error creating transaction for updating player stats: %w", err)
	}
	defer tx.Rollback()
	queryWinner, queryLoser := s.getWinnerLoserQueries(isDraw)

	_, err = tx.Exec(queryWinner, winnerID)
	if err != nil {
		return fmt.Errorf("error executing update statement for winner: %w", err)
	}

	_, err = tx.Exec(queryLoser, loserID)
	if err != nil {
		return fmt.Errorf("error executing update statement for loser: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("error committing update player stats: %w", err)
	}
	return nil
}

func (s *SQLiteStore) getWinnerLoserQueries(isDraw bool) (string, string) {
	var queryWinner, queryLoser string
	if isDraw {
		queryWinner = `
			UPDATE players
			SET draws = draws + 1
			WHERE id = ?
		`
		queryLoser = `
			UPDATE players
			SET draws = draws + 1
			WHERE id = ?
		`
	} else {
		queryWinner = `
			UPDATE players
			SET wins = wins + 1
			WHERE id = ?
		`
		queryLoser = `
			UPDATE players
			SET losses = losses + 1
			WHERE id = ?
		`
	}
	return queryWinner, queryLoser
}

func (s *SQLiteStore) SaveMatchState(matchRecord *protocol.MatchRecord) error {
	query := `
		INSERT INTO matches(id, player_x, player_o, board_state, current_turn, status)
		VALUES(?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET board_state = EXCLUDED.board_state, current_turn = EXCLUDED.current_turn, status = EXCLUDED.status
	`

	_, err := s.db.Exec(query, matchRecord.MatchID, matchRecord.PlayerX, matchRecord.PlayerO, matchRecord.BoardState, matchRecord.Turn, matchRecord.Status)

	if err != nil {
		return fmt.Errorf("error saving match state: %w", err)
	}
	return nil
}
func (s *SQLiteStore) LoadMatchState(matchID string) (*protocol.MatchRecord, error) {
	var matchRecord protocol.MatchRecord
	query := `
		SELECT * FROM matches WHERE id = ?
	`
	row := s.db.QueryRow(query, matchID)

	if err := row.Scan(&matchRecord.MatchID); err != nil {
		return nil, fmt.Errorf("error scanning match record row: %w", err)
	}

	return &matchRecord, nil
}

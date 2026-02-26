package store

import (
	"database/sql"
	"fmt"
	"time"

	_ "modernc.org/sqlite"
)

type Message struct {
	ID     int64
	Sender string
	Text   string
	Format string
	TS     time.Time
}

type DB struct {
	sql *sql.DB
}

func OpenDB(path string) (*DB, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("db: open %s: %w", path, err)
	}

	schema := `
	CREATE TABLE IF NOT EXISTS messages (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		sender TEXT NOT NULL,
		text TEXT NOT NULL,
		format TEXT,
		ts DATETIME DEFAULT CURRENT_TIMESTAMP
	);
	CREATE INDEX IF NOT EXISTS idx_messages_ts ON messages(ts);
	`
	if _, err := db.Exec(schema); err != nil {
		db.Close()
		return nil, fmt.Errorf("db: init schema: %w", err)
	}

	return &DB{sql: db}, nil
}

func (db *DB) Close() error {
	return db.sql.Close()
}

func (db *DB) SaveMessage(sender, text, format string) (int64, error) {
	res, err := db.sql.Exec(
		"INSERT INTO messages (sender, text, format) VALUES (?, ?, ?)",
		sender, text, format,
	)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (db *DB) GetHistory(limit int) ([]Message, error) {
	return db.GetHistoryBefore(0, limit)
}

func (db *DB) GetHistoryBefore(beforeID int64, limit int) ([]Message, error) {
	query := "SELECT id, sender, text, format, ts FROM messages WHERE (? = 0 OR id < ?) ORDER BY ts DESC LIMIT ?"
	rows, err := db.sql.Query(query, beforeID, beforeID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var msgs []Message
	for rows.Next() {
		var m Message
		if err := rows.Scan(&m.ID, &m.Sender, &m.Text, &m.Format, &m.TS); err != nil {
			return nil, err
		}
		msgs = append(msgs, m)
	}

	for i, j := 0, len(msgs)-1; i < j; i, j = i+1, j-1 {
		msgs[i], msgs[j] = msgs[j], msgs[i]
	}

	return msgs, nil
}

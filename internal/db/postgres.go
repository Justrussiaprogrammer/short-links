package db

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/lib/pq"
)

var ErrConflict = errors.New("код уже существует")

const Schema = `CREATE TABLE IF NOT EXISTS links (code TEXT PRIMARY KEY, original_url TEXT NOT NULL);`

type DB struct {
	conn *sql.DB
}

func New(dsn string) (*DB, error) {
	conn, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("не удалось открыть соединение: %w", err)
	}
	if err := conn.Ping(); err != nil {
		return nil, fmt.Errorf("не удалось подключиться к базе: %w", err)
	}
	return &DB{conn: conn}, nil
}

func (d *DB) InitSchema() error {
	_, err := d.conn.Exec(Schema)
	return err
}

func (d *DB) Save(code string, originalURL string) error {
	_, err := d.conn.Exec(`INSERT INTO links (code, original_url) VALUES ($1, $2)`, code, originalURL)
	if err != nil {
		if pqErr, ok := err.(*pq.Error); ok {
			if pqErr.Code == "23505" {
				return ErrConflict
			}
		}
		return err
	}
	return nil
}

func (d *DB) Get(code string) (string, error) {
	var url string
	err := d.conn.QueryRow(`SELECT original_url FROM links WHERE code = $1`, code).Scan(&url)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return url, nil
}

func (d *DB) Delete(code string) error {
	_, err := d.conn.Exec(`DELETE FROM links WHERE code = $1`, code)
	return err
}

func (d *DB) ClearAll() error {
	_, err := d.conn.Exec(`DELETE FROM links`)
	return err
}

func (d *DB) Close() error {
	return d.conn.Close()
}

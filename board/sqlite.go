package main

import (
	"context"
	"database/sql"
	"errors"

	_ "modernc.org/sqlite"
)

type SQLite struct {
	db *sql.DB
}

func OpenSQLite(path string) (*SQLite, error) {
	db, err := sql.Open("sqlite", path+"?_pragma=busy_timeout(5000)")
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS flights
		(code TEXT PRIMARY KEY, origin TEXT, destination TEXT, seats INTEGER)`)
	if err != nil {
		return nil, errors.Join(err, db.Close())
	}
	return &SQLite{db: db}, nil
}

func (s *SQLite) Save(ctx context.Context, f Flight) error {
	_, err := s.db.ExecContext(ctx,
		"REPLACE INTO flights (code, origin, destination, seats) VALUES (?, ?, ?, ?)",
		f.Code, f.From, f.To, f.Seats)
	return err
}

func (s *SQLite) Find(ctx context.Context, code string) (Flight, error) {
	f := Flight{Code: code}
	err := s.db.QueryRowContext(ctx,
		"SELECT origin, destination, seats FROM flights WHERE code = ?", code,
	).Scan(&f.From, &f.To, &f.Seats)
	if errors.Is(err, sql.ErrNoRows) {
		return Flight{}, ErrNotFound
	}
	return f, err
}

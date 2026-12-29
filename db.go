package main

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

// openDatabase connects and makes the tables on the first start. Safe every time: it never changes one that is there.
func openDatabase(ctx context.Context, url string) (*pgxpool.Pool, error) {
	config, err := pgxpool.ParseConfig(url)
	if err != nil {
		return nil, err
	}
	config.MaxConns = 5
	db, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return nil, err
	}
	_, err = db.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS api_users (
			id SERIAL PRIMARY KEY, email TEXT UNIQUE NOT NULL, password TEXT NOT NULL, created_at TIMESTAMPTZ NOT NULL DEFAULT now());
		CREATE TABLE IF NOT EXISTS api_sessions (
			token TEXT PRIMARY KEY, user_id INT NOT NULL REFERENCES api_users(id) ON DELETE CASCADE, ends_at TIMESTAMPTZ NOT NULL);
		CREATE TABLE IF NOT EXISTS api_notes (
			id SERIAL PRIMARY KEY, user_id INT NOT NULL REFERENCES api_users(id) ON DELETE CASCADE, text TEXT NOT NULL, created_at TIMESTAMPTZ NOT NULL DEFAULT now());`)
	return db, err
}

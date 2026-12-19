package store

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Store struct {
	pool *pgxpool.Pool
}

type Record struct {
	ID        int64     `json:"id"`
	URL       string    `json:"url"`
	Status    int       `json:"status"`
	Error     string    `json:"error"`
	CheckedAt time.Time `json:"checked_at"`
}

func New(ctx context.Context, connString string) (*Store, error){
	pool, err := pgxpool.New(ctx, connString)
	const createTableQuery = `
	CREATE TABLE IF NOT EXISTS check_results (
		id SERIAL PRIMARY KEY,
		url TEXT NOT NULL,
		status INT NOT NULL,
		error TEXT NOT NULL DEFAULT '',
		checked_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
	);`

	if _, err := pool.Exec(ctx, createTableQuery); err != nil {
		return nil, fmt.Errorf("failed to create check_results table: %w", err)
	}
	if err != nil{
		return nil, err
	}
	if err := pool.Ping(ctx); err != nil{
		return nil, err
	}
	return &Store{pool: pool}, nil
}

func (s *Store) SaveResults(ctx context.Context, url string, status int, errMsg string) error{
	_, err := s.pool.Exec(
		ctx,
		`INSERT INTO check_results (url, status, error) VALUES ($1, $2, $3)`,
		url, status, errMsg)

	return err
}

func (s *Store) ListResults(ctx context.Context, limit int) ([]Record, error){
	rows, err := s.pool.Query(
		ctx,
		`SELECT id, url, status, error, checked_at
			 FROM check_results
			 ORDER BY checked_at DESC
			 LIMIT $1`,
			 limit,)

	if err != nil{
		return nil, err
	}
	defer rows.Close()

	var records []Record
	for rows.Next(){
		var r Record
		if err := rows.Scan(&r.ID, &r.URL, &r.Status, &r.Error, &r.CheckedAt); err != nil{
			return nil, err
		}
		records = append(records, r)
	}
	return records, rows.Err()
}

func (s *Store) Close() {
	s.pool.Close()
}
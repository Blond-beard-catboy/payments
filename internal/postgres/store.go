package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/blond-beard-catboy/payments/internal/domain"
)

type Store struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool}
}

func (s *Store) Ping(ctx context.Context) error {
	return s.pool.Ping(ctx)
}

func (s *Store) ListRecords(ctx context.Context) ([]domain.Record, error) {
	rows, err := s.pool.Query(ctx, "SELECT id, name, created_at FROM service_records ORDER BY id DESC LIMIT 100")
	if err != nil {
		return nil, fmt.Errorf("query records: %w", err)
	}
	defer rows.Close()

	records := make([]domain.Record, 0)
	for rows.Next() {
		var record domain.Record
		if err := rows.Scan(&record.ID, &record.Name, &record.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan record: %w", err)
		}
		records = append(records, record)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate records: %w", err)
	}
	return records, nil
}

func (s *Store) CreateRecord(ctx context.Context, name string) (domain.Record, error) {
	var record domain.Record
	err := s.pool.QueryRow(ctx, "INSERT INTO service_records (name) VALUES ($1) RETURNING id, name, created_at", name).Scan(
		&record.ID,
		&record.Name,
		&record.CreatedAt,
	)
	if err != nil {
		return domain.Record{}, fmt.Errorf("insert record: %w", err)
	}
	return record, nil
}

package store

import (
	"context"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/satriaardiperdana-2020/go-save-json-proto-postgresql/internal/repository/postgresql"
)

type Store struct {
	*postgresql.Queries
	pool *pgxpool.Pool
}

func NewStore(pool *pgxpool.Pool) *Store {
	return &Store{
		Queries: postgresql.New(pool),
		pool:    pool,
	}
}

func (s *Store) CreateTransactionOrderProduct(ctx context.Context, tbtopNote []byte) (*postgresql.TbTransactionOrderProduct, error) {
	result, err := s.Queries.CreateTransactionOrderProduct(ctx, tbtopNote)
	if err != nil {
		return nil, err
	}
	return &result, nil
}

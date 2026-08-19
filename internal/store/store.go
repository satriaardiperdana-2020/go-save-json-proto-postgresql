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

func (s *Store) CreateTransactionOrderProduct(ctx context.Context, tbtopQuantity int32, tbtopNote []byte) (*postgresql.TbTransactionOrderProduct, error) {
	result, err := s.Queries.CreateTransactionOrderProduct(ctx, postgresql.CreateTransactionOrderProductParams{
		TbtopNote:     tbtopNote,
		TbtopQuantity: tbtopQuantity,
	})
	if err != nil {
		return nil, err
	}
	return &result, nil
}

// GetProductSummary fetches a single product summary by ID
func (s *Store) GetProductSummary(ctx context.Context, id int64) (postgresql.GetProductSummaryRow, error) {
	return s.Queries.GetProductSummary(ctx, id)
}

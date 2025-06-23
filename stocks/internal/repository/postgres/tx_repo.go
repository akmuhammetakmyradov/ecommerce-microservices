package postgres

import (
	"context"
	"errors"
	"log"
	"stocks/internal/repository/interfaces"
	"stocks/pkg/postgresql"

	"github.com/jackc/pgx/v5"
)

func (s *stockRepo) WithTransaction(ctx context.Context, opts pgx.TxOptions, transactionFn func(store interfaces.Repository) error) error {
	tx, err := s.db.BeginTx(ctx, opts)
	if err != nil {
		return err
	}

	defer func() {
		if rbErr := tx.Rollback(ctx); rbErr != nil {
			log.Printf("postgres:[WithTransaction]: failed to rollback transaction: %v", rbErr)
		} else {
			log.Printf("postgres:[WithTransaction]: transaction rolled back due to error: %v", err)
		}
	}()

	clientTx, ok := tx.(postgresql.Client)
	if !ok {
		return errors.New("tx does not implement Client")
	}

	txRepo := &stockRepo{
		db: clientTx,
	}

	err = transactionFn(txRepo)

	if err != nil {
		return err
	}

	return tx.Commit(ctx)
}

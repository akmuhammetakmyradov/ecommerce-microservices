package service

import (
	"context"
	"stocks/internal/repository/interfaces"

	"github.com/jackc/pgx/v5"
)

func (s *Service) WithTransaction(
	ctx context.Context,
	txStarter interfaces.TxRepo,
	opts pgx.TxOptions,
	fn func(tx pgx.Tx) error,
) error {
	tx, err := txStarter.BeginTx(ctx, opts)
	if err != nil {
		return err
	}

	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback(ctx)
			panic(p)
		} else if err != nil {
			_ = tx.Rollback(ctx)
		}
	}()

	err = fn(tx)

	if err != nil {
		return err
	}

	return tx.Commit(ctx)
}

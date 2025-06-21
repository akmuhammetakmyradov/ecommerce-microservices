package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"
)

func (r *stockRepo) BeginTx(ctx context.Context, opts pgx.TxOptions) (pgx.Tx, error) {
	return r.db.BeginTx(ctx, opts)
}

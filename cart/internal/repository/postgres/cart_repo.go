package postgres

import (
	"cart/internal/repository/interfaces"

	"github.com/jackc/pgx/v4/pgxpool"
)

type cartRepo struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) interfaces.CartRepository {
	return &cartRepo{db: db}
}

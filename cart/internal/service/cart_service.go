package service

import (
	"cart/internal/repository/interfaces"
)

type Service struct {
	repo interfaces.CartRepository
}

func NewService(repo interfaces.CartRepository) *Service {
	return &Service{
		repo: repo,
	}
}

package service

import (
	"context"

	"github.com/balance-service/internal/model"
	"github.com/balance-service/internal/repository"
)

// Service wraps the repository with business logic.
type Service struct {
	repo *repository.Repository
}

func New(repo *repository.Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) GetBalance(ctx context.Context, userID uint64) (string, error) {
	return s.repo.GetBalance(ctx, userID)
}

func (s *Service) ApplyTransaction(
	ctx context.Context,
	userID uint64,
	req *model.TransactionRequest,
	sourceType model.SourceType,
) (string, error) {
	return s.repo.ApplyTransaction(ctx, userID, req, sourceType)
}

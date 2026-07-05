package usecases

import (
	"context"

	"github.com/google/uuid"
	"github.com/naren/b2b-backend/internal/domain/entities"
	"github.com/naren/b2b-backend/internal/domain/repositories"
)

type PayoutUseCase interface {
	CreatePayout(ctx context.Context, payout *entities.PayoutTransaction) error
	GetPayouts(ctx context.Context, donorID *uuid.UUID, page, limit int) ([]*entities.PayoutTransaction, int64, error)
}

type payoutUseCase struct {
	payoutRepo repositories.PayoutRepository
}

func NewPayoutUseCase(repo repositories.PayoutRepository) PayoutUseCase {
	return &payoutUseCase{payoutRepo: repo}
}

func (uc *payoutUseCase) CreatePayout(ctx context.Context, payout *entities.PayoutTransaction) error {
	return uc.payoutRepo.Create(ctx, payout)
}

func (uc *payoutUseCase) GetPayouts(ctx context.Context, donorID *uuid.UUID, page, limit int) ([]*entities.PayoutTransaction, int64, error) {
	return uc.payoutRepo.FindAll(ctx, donorID, page, limit)
}

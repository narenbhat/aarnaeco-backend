package usecases

import (
	"context"

	"github.com/google/uuid"
	"github.com/naren/b2b-backend/internal/domain/repositories"
)

type ESGReport struct {
	TotalVolume float64 `json:"total_volume"`
	CO2Offset   float64 `json:"co2_offset"`
	MoneyEarned float64 `json:"money_earned"`
	Pickups     int     `json:"pickups"`
}

type DonorUseCase interface {
	GetESGReport(ctx context.Context, donorID uuid.UUID) (*ESGReport, error)
}

type donorUseCase struct {
	pickupRepo repositories.PickupRequestRepository
}

func NewDonorUseCase(pickupRepo repositories.PickupRequestRepository) DonorUseCase {
	return &donorUseCase{pickupRepo: pickupRepo}
}

func (u *donorUseCase) GetESGReport(ctx context.Context, donorID uuid.UUID) (*ESGReport, error) {
	reqs, err := u.pickupRepo.FindCompletedByDonorID(ctx, donorID)
	if err != nil {
		return nil, err
	}

	var totalVolume float64
	var totalMoney float64
	for _, req := range reqs {
		if req.ActualVolume != nil {
			totalVolume += *req.ActualVolume
		}
		if req.PayoutAmount != nil {
			totalMoney += *req.PayoutAmount
		}
	}

	co2Offset := totalVolume * 2.5

	return &ESGReport{
		TotalVolume: totalVolume,
		CO2Offset:   co2Offset,
		MoneyEarned: totalMoney,
		Pickups:     len(reqs),
	}, nil
}

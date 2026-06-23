package usecases

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/naren/b2b-backend/internal/application/dto"
	"github.com/naren/b2b-backend/internal/domain/entities"
	"github.com/naren/b2b-backend/internal/domain/repositories"
)

var (
	ErrLotNotFound = errors.New("auction lot not found")
	ErrBidTooLow   = errors.New("bid price must be higher than the floor price and current highest bid")
	ErrLotClosed   = errors.New("auction lot is already closed or not active")
)

type AuctionUseCase interface {
	CreateAuctionLot(ctx context.Context, req dto.CreateAuctionLotRequest) (*dto.AuctionLotResponse, error)
	UpdateAuctionStatus(ctx context.Context, id uuid.UUID, req dto.UpdateAuctionStatusRequest) (*dto.AuctionLotResponse, error)
	PlaceBid(ctx context.Context, lotID uuid.UUID, recyclerID uuid.UUID, req dto.CreateBidRequest) (*dto.BidResponse, error)
	GetLotByID(ctx context.Context, id uuid.UUID) (*dto.AuctionLotResponse, error)
	GetAllLots(ctx context.Context, status string) ([]*dto.AuctionLotResponse, error)
}

type auctionUseCase struct {
	lotRepo repositories.AuctionLotRepository
}

func NewAuctionUseCase(lotRepo repositories.AuctionLotRepository) AuctionUseCase {
	return &auctionUseCase{
		lotRepo: lotRepo,
	}
}

func (u *auctionUseCase) CreateAuctionLot(ctx context.Context, req dto.CreateAuctionLotRequest) (*dto.AuctionLotResponse, error) {
	lot := &entities.AuctionLot{
		WarehouseID: req.WarehouseID,
		BatchNumber: req.BatchNumber,
		Grade:       req.Grade,
		TotalVolume: req.TotalVolume,
		FloorPrice:  req.FloorPrice,
		Status:      "DRAFT",
		ClosesAt:    req.ClosesAt,
	}

	if err := u.lotRepo.Create(ctx, lot); err != nil {
		return nil, err
	}

	return mapToAuctionLotResponse(lot), nil
}

func (u *auctionUseCase) UpdateAuctionStatus(ctx context.Context, id uuid.UUID, req dto.UpdateAuctionStatusRequest) (*dto.AuctionLotResponse, error) {
	lot, err := u.lotRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if lot == nil {
		return nil, ErrLotNotFound
	}

	lot.Status = req.Status
	lot.UpdatedAt = time.Now()

	if err := u.lotRepo.Update(ctx, lot); err != nil {
		return nil, err
	}

	return mapToAuctionLotResponse(lot), nil
}

func (u *auctionUseCase) PlaceBid(ctx context.Context, lotID uuid.UUID, recyclerID uuid.UUID, req dto.CreateBidRequest) (*dto.BidResponse, error) {
	lot, err := u.lotRepo.FindByID(ctx, lotID)
	if err != nil {
		return nil, err
	}
	if lot == nil {
		return nil, ErrLotNotFound
	}

	// Validate lot status and closing time
	if lot.Status != "ACTIVE" || time.Now().After(lot.ClosesAt) {
		return nil, ErrLotClosed
	}

	// Verify bid is higher than floor price
	if req.PricePerL < lot.FloorPrice {
		return nil, ErrBidTooLow
	}

	// Verify bid is higher than current highest bid
	highestBid := 0.0
	for _, b := range lot.Bids {
		if b.PricePerL > highestBid {
			highestBid = b.PricePerL
		}
	}
	if req.PricePerL <= highestBid {
		return nil, ErrBidTooLow
	}

	bid := &entities.Bid{
		LotID:       lotID,
		RecyclerID:  recyclerID,
		PricePerL:   req.PricePerL,
		TotalAmount: req.PricePerL * lot.TotalVolume,
	}

	if err := u.lotRepo.CreateBid(ctx, bid); err != nil {
		return nil, err
	}

	// Fetch to populate associations
	bids, err := u.lotRepo.FindBidsByLotID(ctx, lotID)
	if err == nil {
		for _, b := range bids {
			if b.ID == bid.ID {
				return mapToBidResponse(b), nil
			}
		}
	}

	return mapToBidResponse(bid), nil
}

func (u *auctionUseCase) GetLotByID(ctx context.Context, id uuid.UUID) (*dto.AuctionLotResponse, error) {
	lot, err := u.lotRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if lot == nil {
		return nil, ErrLotNotFound
	}
	return mapToAuctionLotResponse(lot), nil
}

func (u *auctionUseCase) GetAllLots(ctx context.Context, status string) ([]*dto.AuctionLotResponse, error) {
	lots, err := u.lotRepo.FindAll(ctx, status)
	if err != nil {
		return nil, err
	}

	var res []*dto.AuctionLotResponse
	for _, lot := range lots {
		res = append(res, mapToAuctionLotResponse(lot))
	}
	return res, nil
}

func mapToBidResponse(b *entities.Bid) *dto.BidResponse {
	res := &dto.BidResponse{
		ID:          b.ID,
		LotID:       b.LotID,
		RecyclerID:  b.RecyclerID,
		PricePerL:   b.PricePerL,
		TotalAmount: b.TotalAmount,
		CreatedAt:   b.CreatedAt,
	}

	if b.Recycler.ID != uuid.Nil {
		res.Recycler = mapToUserResponse(&b.Recycler)
	}

	return res
}

func mapToAuctionLotResponse(l *entities.AuctionLot) *dto.AuctionLotResponse {
	var bids []dto.BidResponse
	for _, b := range l.Bids {
		bids = append(bids, *mapToBidResponse(&b))
	}

	return &dto.AuctionLotResponse{
		ID:          l.ID,
		WarehouseID: l.WarehouseID,
		BatchNumber: l.BatchNumber,
		Grade:       l.Grade,
		TotalVolume: l.TotalVolume,
		FloorPrice:  l.FloorPrice,
		Status:      l.Status,
		ClosesAt:    l.ClosesAt,
		Bids:        bids,
		CreatedAt:   l.CreatedAt,
		UpdatedAt:   l.UpdatedAt,
	}
}

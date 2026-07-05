package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/naren/b2b-backend/internal/domain/entities"
	"gorm.io/gorm"
)

type PostgresPayoutRepository struct {
	db *gorm.DB
}

func NewPostgresPayoutRepository(db *gorm.DB) *PostgresPayoutRepository {
	return &PostgresPayoutRepository{db: db}
}

func (r *PostgresPayoutRepository) Create(ctx context.Context, payout *entities.PayoutTransaction) error {
	return r.db.WithContext(ctx).Create(payout).Error
}

func (r *PostgresPayoutRepository) FindByID(ctx context.Context, id uuid.UUID) (*entities.PayoutTransaction, error) {
	var payout entities.PayoutTransaction
	if err := r.db.WithContext(ctx).First(&payout, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &payout, nil
}

func (r *PostgresPayoutRepository) FindAll(ctx context.Context, donorID *uuid.UUID, page, limit int) ([]*entities.PayoutTransaction, int64, error) {
	var payouts []*entities.PayoutTransaction
	var total int64

	query := r.db.WithContext(ctx).Model(&entities.PayoutTransaction{})

	if donorID != nil {
		query = query.Where("donor_id = ?", donorID)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * limit
	if err := query.Offset(offset).Limit(limit).Order("created_at desc").Find(&payouts).Error; err != nil {
		return nil, 0, err
	}

	return payouts, total, nil
}

func (r *PostgresPayoutRepository) Update(ctx context.Context, payout *entities.PayoutTransaction) error {
	return r.db.WithContext(ctx).Save(payout).Error
}

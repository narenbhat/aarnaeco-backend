package repository

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/naren/b2b-backend/internal/domain/entities"
	"github.com/naren/b2b-backend/internal/domain/repositories"
	"gorm.io/gorm"
)

type postgresCollectorRepository struct {
	db *gorm.DB
}

func NewPostgresCollectorRepository(db *gorm.DB) repositories.CollectorRepository {
	return &postgresCollectorRepository{db: db}
}

func (r *postgresCollectorRepository) EndActiveShift(ctx context.Context, collectorID uuid.UUID) error {
	var active entities.CollectorShift
	if err := r.db.WithContext(ctx).Where("collector_id = ? AND ended_at IS NULL", collectorID).First(&active).Error; err == nil {
		now := time.Now()
		active.EndedAt = &now
		return r.db.WithContext(ctx).Save(&active).Error
	}
	return nil
}

func (r *postgresCollectorRepository) CreateShift(ctx context.Context, shift *entities.CollectorShift) error {
	return r.db.WithContext(ctx).Create(shift).Error
}

func (r *postgresCollectorRepository) GetActiveShift(ctx context.Context, collectorID uuid.UUID) (*entities.CollectorShift, error) {
	var shift entities.CollectorShift
	err := r.db.WithContext(ctx).Where("collector_id = ? AND ended_at IS NULL", collectorID).First(&shift).Error
	return &shift, err
}

func (r *postgresCollectorRepository) CreateIssue(ctx context.Context, issue *entities.CollectorIssue) error {
	return r.db.WithContext(ctx).Create(issue).Error
}

func (r *postgresCollectorRepository) UpdatePickupStatus(ctx context.Context, pickupID uuid.UUID, status string) error {
	var pr entities.PickupRequest
	if err := r.db.WithContext(ctx).First(&pr, "id = ?", pickupID).Error; err == nil {
		pr.Status = status
		return r.db.WithContext(ctx).Save(&pr).Error
	}
	return nil
}

func (r *postgresCollectorRepository) UpdateCollectorLocation(ctx context.Context, collectorID uuid.UUID, lat, lon float64) error {
	return r.db.WithContext(ctx).Model(&entities.User{}).Where("id = ?", collectorID).Updates(map[string]interface{}{
		"current_latitude":  lat,
		"current_longitude": lon,
	}).Error
}

func (r *postgresCollectorRepository) CreateLocationLog(ctx context.Context, log *entities.CollectorLocation) error {
	return r.db.WithContext(ctx).Create(log).Error
}

func (r *postgresCollectorRepository) GetUndepositedVolume(ctx context.Context, collectorID uuid.UUID) (float64, error) {
	var totalVolume float64
	err := r.db.WithContext(ctx).Model(&entities.PickupRequest{}).
		Where("collector_id = ? AND status = 'COMPLETED' AND discharged = false", collectorID).
		Select("COALESCE(SUM(actual_volume), 0)").
		Scan(&totalVolume).Error
	return totalVolume, err
}

func (r *postgresCollectorRepository) DepositOilTransaction(ctx context.Context, collectorID uuid.UUID, tankID uuid.UUID, addedVolume float64) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var tank entities.Tank
		if err := tx.First(&tank, "id = ?", tankID).Error; err != nil {
			return err
		}

		newVolume := tank.CurrentVolume + addedVolume
		if err := tx.Model(&tank).Update("current_volume", newVolume).Error; err != nil {
			return err
		}

		if err := tx.Model(&entities.PickupRequest{}).
			Where("collector_id = ? AND status = 'COMPLETED' AND discharged = false", collectorID).
			Update("discharged", true).Error; err != nil {
			return err
		}

		return nil
	})
}

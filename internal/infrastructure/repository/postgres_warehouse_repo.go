package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/naren/b2b-backend/internal/domain/entities"
	"github.com/naren/b2b-backend/internal/domain/repositories"
	"gorm.io/gorm"
)

type postgresWarehouseRepository struct {
	db *gorm.DB
}

func NewPostgresWarehouseRepository(db *gorm.DB) repositories.WarehouseRepository {
	return &postgresWarehouseRepository{db: db}
}

func (r *postgresWarehouseRepository) WeighInTransaction(ctx context.Context, delivery *entities.InboundDelivery, tankUUID *uuid.UUID) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(delivery).Error; err != nil {
			return err
		}

		var pr entities.PickupRequest
		if err := tx.First(&pr, "id = ?", delivery.PickupRequestID).Error; err != nil {
			return err
		}

		pr.Status = "COMPLETED"
		pr.Discharged = true
		if err := tx.Save(&pr).Error; err != nil {
			return err
		}

		if tankUUID != nil && !delivery.IsFlagged {
			var tank entities.Tank
			if err := tx.First(&tank, "id = ?", *tankUUID).Error; err == nil {
				newVolume := tank.CurrentVolume + delivery.ScaleReading
				if newVolume <= tank.Capacity {
					if err := tx.Model(&tank).Update("current_volume", newVolume).Error; err != nil {
						return err
					}
				}
			}
		}
		return nil
	})
}

func (r *postgresWarehouseRepository) CreateRejectionLog(ctx context.Context, log *entities.RejectionLog) error {
	return r.db.WithContext(ctx).Create(log).Error
}

func (r *postgresWarehouseRepository) CreateManifestTransaction(ctx context.Context, manifest *entities.OutboundManifest, tankID uuid.UUID) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var tank entities.Tank
		if err := tx.First(&tank, "id = ?", tankID).Error; err != nil {
			return err
		}
		
		newVol := tank.CurrentVolume - manifest.VolumeLiters
		if err := tx.Model(&tank).Update("current_volume", newVol).Error; err != nil {
			return err
		}

		if err := tx.Create(manifest).Error; err != nil {
			return err
		}

		return nil
	})
}

func (r *postgresWarehouseRepository) ListManifests(ctx context.Context) ([]entities.OutboundManifest, error) {
	var list []entities.OutboundManifest
	err := r.db.WithContext(ctx).Order("created_at desc").Find(&list).Error
	return list, err
}

func (r *postgresWarehouseRepository) CreateReconciliation(ctx context.Context, recon *entities.StockReconciliation) error {
	return r.db.WithContext(ctx).Create(recon).Error
}

func (r *postgresWarehouseRepository) ListReconciliations(ctx context.Context) ([]entities.StockReconciliation, error) {
	var list []entities.StockReconciliation
	err := r.db.WithContext(ctx).Order("created_at desc").Find(&list).Error
	return list, err
}

func (r *postgresWarehouseRepository) CreateEmergencyIncident(ctx context.Context, incident *entities.EmergencyIncident) error {
	return r.db.WithContext(ctx).Create(incident).Error
}

func (r *postgresWarehouseRepository) TransferTransaction(ctx context.Context, transfer *entities.InterWarehouseTransfer) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(transfer).Error; err != nil {
			return err
		}

		if transfer.Status == "COMPLETED" {
			var srcTank, destTank entities.Tank
			if err := tx.First(&srcTank, "id = ?", transfer.SourceTankID).Error; err != nil {
				return err
			}
			if err := tx.First(&destTank, "id = ?", transfer.DestTankID).Error; err != nil {
				return err
			}
			
			if err := tx.Model(&srcTank).Update("current_volume", srcTank.CurrentVolume-transfer.VolumeLiters).Error; err != nil {
				return err
			}
			if err := tx.Model(&destTank).Update("current_volume", destTank.CurrentVolume+transfer.VolumeLiters).Error; err != nil {
				return err
			}
		}

		return nil
	})
}

func (r *postgresWarehouseRepository) ListTransfers(ctx context.Context) ([]entities.InterWarehouseTransfer, error) {
	var list []entities.InterWarehouseTransfer
	err := r.db.WithContext(ctx).Order("created_at desc").Find(&list).Error
	return list, err
}

func (r *postgresWarehouseRepository) GetStaff(ctx context.Context) ([]entities.User, error) {
	var staff []entities.User
	err := r.db.WithContext(ctx).Joins("JOIN user_roles ON user_roles.user_id = users.id").
		Joins("JOIN roles ON roles.id = user_roles.role_id").
		Where("roles.name IN (?)", []string{"WAREHOUSE_ADMIN", "WAREHOUSE_OPERATOR", "QA_TECHNICIAN"}).
		Find(&staff).Error
	return staff, err
}

func (r *postgresWarehouseRepository) GetPickupRequest(ctx context.Context, pickupID uuid.UUID) (*entities.PickupRequest, error) {
	var pr entities.PickupRequest
	err := r.db.WithContext(ctx).First(&pr, "id = ?", pickupID).Error
	return &pr, err
}

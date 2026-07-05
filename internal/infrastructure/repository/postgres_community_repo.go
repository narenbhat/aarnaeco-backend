package repository

import (
	"context"

	"github.com/naren/b2b-backend/internal/domain/repositories"
	"gorm.io/gorm"
)

type postgresCommunityRepository struct {
	db *gorm.DB
}

func NewPostgresCommunityRepository(db *gorm.DB) repositories.CommunityRepository {
	return &postgresCommunityRepository{db: db}
}

func (r *postgresCommunityRepository) GetRankRows(ctx context.Context, city string) ([]repositories.RankRow, error) {
	var ranks []repositories.RankRow
	err := r.db.WithContext(ctx).Raw(`
		SELECT 
			u.id as donor_id, 
			COALESCE(SUM(pr.actual_volume), 0) as total_volume
		FROM users u
		LEFT JOIN pickup_requests pr ON u.id = pr.donor_id AND pr.status IN ('COMPLETED', 'COLLECTED')
		JOIN user_roles ur ON u.id = ur.user_id
		JOIN roles ro ON ur.role_id = ro.id
		WHERE ro.name = 'DONOR' AND u.city = ? AND u.deleted_at IS NULL
		GROUP BY u.id
		ORDER BY total_volume DESC
	`, city).Scan(&ranks).Error
	return ranks, err
}

func (r *postgresCommunityRepository) GetLeaderboard(ctx context.Context, city string, limit int) ([]repositories.LeaderboardRow, error) {
	var rawLeaderboard []repositories.LeaderboardRow
	err := r.db.WithContext(ctx).Raw(`
		SELECT 
			u.id, 
			u.first_name, 
			u.last_name, 
			u.city, 
			COALESCE(SUM(pr.actual_volume), 0) as total_volume
		FROM users u
		LEFT JOIN pickup_requests pr ON u.id = pr.donor_id AND pr.status IN ('COMPLETED', 'COLLECTED')
		JOIN user_roles ur ON u.id = ur.user_id
		JOIN roles ro ON ur.role_id = ro.id
		WHERE ro.name = 'DONOR' AND u.city = ? AND u.deleted_at IS NULL
		GROUP BY u.id
		ORDER BY total_volume DESC
		LIMIT ?
	`, city, limit).Scan(&rawLeaderboard).Error
	return rawLeaderboard, err
}

func (r *postgresCommunityRepository) GetStream(ctx context.Context, city string, limit int) ([]repositories.StreamRawRow, error) {
	var rawStream []repositories.StreamRawRow
	err := r.db.WithContext(ctx).Raw(`
		SELECT 
			pr.id, 
			COALESCE(pr.actual_volume, 0) as actual_volume, 
			pr.updated_at, 
			u.first_name, 
			u.last_name
		FROM pickup_requests pr
		JOIN users u ON pr.donor_id = u.id
		WHERE u.city = ? AND pr.status IN ('COMPLETED', 'COLLECTED')
		ORDER BY pr.updated_at DESC
		LIMIT ?
	`, city, limit).Scan(&rawStream).Error
	return rawStream, err
}

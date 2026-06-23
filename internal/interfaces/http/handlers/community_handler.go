package handlers

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/naren/b2b-backend/internal/domain/entities"
	"github.com/naren/b2b-backend/pkg/response"
	"gorm.io/gorm"
)

type CommunityHandler struct {
	db *gorm.DB
}

func NewCommunityHandler(db *gorm.DB) *CommunityHandler {
	return &CommunityHandler{db: db}
}

func startOfWeek(t time.Time) time.Time {
	weekday := int(t.Weekday())
	if weekday == 0 {
		weekday = 7 // Sunday is 7
	}
	daysToSubtract := weekday - 1
	year, month, day := t.Date()
	monday := time.Date(year, month, day, 0, 0, 0, 0, t.Location()).AddDate(0, 0, -daysToSubtract)
	return monday
}

func (h *CommunityHandler) GetCommunitySummary(c *gin.Context) {
	uID, exists := c.Get("UserID")
	if !exists {
		response.Unauthorized(c, "Session not found")
		return
	}
	userID, ok := uID.(uuid.UUID)
	if !ok {
		response.Unauthorized(c, "Invalid user identifier")
		return
	}

	var user entities.User
	if err := h.db.First(&user, "id = ?", userID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.NotFound(c, "User not found")
			return
		}
		response.InternalServerError(c, err.Error())
		return
	}

	city := user.City
	if city == "" {
		city = "Chennai"
	}

	var pickups []entities.PickupRequest
	if err := h.db.Where("donor_id = ? AND status IN ('COMPLETED', 'COLLECTED')", userID).Order("scheduled_slot DESC").Find(&pickups).Error; err != nil {
		response.InternalServerError(c, err.Error())
		return
	}

	var totalVolume float64
	for _, p := range pickups {
		if p.ActualVolume != nil {
			totalVolume += *p.ActualVolume
		}
	}

	// Calculate weekly streak
	weeksMap := make(map[string]bool)
	for _, p := range pickups {
		wStart := startOfWeek(p.ScheduledSlot)
		weeksMap[wStart.Format("2006-01-02")] = true
	}

	currentWStart := startOfWeek(time.Now())
	streak := 0
	if weeksMap[currentWStart.Format("2006-01-02")] {
		streak = 1
		checkWeek := currentWStart.AddDate(0, 0, -7)
		for {
			if weeksMap[checkWeek.Format("2006-01-02")] {
				streak++
				checkWeek = checkWeek.AddDate(0, 0, -7)
			} else {
				break
			}
		}
	} else {
		prevWStart := currentWStart.AddDate(0, 0, -7)
		if weeksMap[prevWStart.Format("2006-01-02")] {
			streak = 1
			checkWeek := prevWStart.AddDate(0, 0, -7)
			for {
				if weeksMap[checkWeek.Format("2006-01-02")] {
					streak++
					checkWeek = checkWeek.AddDate(0, 0, -7)
				} else {
					break
				}
			}
		}
	}

	tier := "Bronze Partner"
	nextTier := "Silver Partner"
	targetVolume := 100.0
	if totalVolume >= 1000 {
		tier = "Platinum Partner"
		nextTier = "Ultimate Perks"
		targetVolume = 2500.0
	} else if totalVolume >= 500 {
		tier = "Gold Partner"
		nextTier = "Platinum Partner"
		targetVolume = 1000.0
	} else if totalVolume >= 100 {
		tier = "Silver Partner"
		nextTier = "Gold Partner"
		targetVolume = 500.0
	}

	progressPercentage := (totalVolume / targetVolume) * 100.0
	if progressPercentage > 100.0 {
		progressPercentage = 100.0
	}

	// Calculate user rank in city
	type RankRow struct {
		DonorID     uuid.UUID
		TotalVolume float64
	}
	var ranks []RankRow
	h.db.Raw(`
		SELECT 
			u.id as donor_id, 
			COALESCE(SUM(pr.actual_volume), 0) as total_volume
		FROM users u
		LEFT JOIN pickup_requests pr ON u.id = pr.donor_id AND pr.status IN ('COMPLETED', 'COLLECTED')
		JOIN user_roles ur ON u.id = ur.user_id
		JOIN roles r ON ur.role_id = r.id
		WHERE r.name = 'DONOR' AND u.city = ? AND u.deleted_at IS NULL
		GROUP BY u.id
		ORDER BY total_volume DESC
	`, city).Scan(&ranks)

	var cityTotalVolume float64
	myRank := 1
	for idx, r := range ranks {
		cityTotalVolume += r.TotalVolume
		if r.DonorID == userID {
			myRank = idx + 1
		}
	}

	response.Success(c, http.StatusOK, "Community summary retrieved successfully", gin.H{
		"streak_weeks":        streak,
		"total_volume":        totalVolume,
		"tier":                tier,
		"next_tier":           nextTier,
		"target_volume":       targetVolume,
		"progress_percentage": progressPercentage,
		"city":                city,
		"rank":                myRank,
		"total_partners":      len(ranks),
		"city_total_volume":   cityTotalVolume,
	})
}

func (h *CommunityHandler) GetCommunityLeaderboard(c *gin.Context) {
	uID, exists := c.Get("UserID")
	if !exists {
		response.Unauthorized(c, "Session not found")
		return
	}
	userID, ok := uID.(uuid.UUID)
	if !ok {
		response.Unauthorized(c, "Invalid user identifier")
		return
	}

	var user entities.User
	if err := h.db.First(&user, "id = ?", userID).Error; err != nil {
		response.InternalServerError(c, err.Error())
		return
	}

	city := user.City
	if city == "" {
		city = "Chennai"
	}

	type LeaderboardRow struct {
		ID          uuid.UUID `json:"id"`
		FirstName   string    `json:"first_name"`
		LastName    string    `json:"last_name"`
		City        string    `json:"city"`
		TotalVolume float64   `json:"total_volume"`
	}
	var rawLeaderboard []LeaderboardRow
	h.db.Raw(`
		SELECT 
			u.id, 
			u.first_name, 
			u.last_name, 
			u.city, 
			COALESCE(SUM(pr.actual_volume), 0) as total_volume
		FROM users u
		LEFT JOIN pickup_requests pr ON u.id = pr.donor_id AND pr.status IN ('COMPLETED', 'COLLECTED')
		JOIN user_roles ur ON u.id = ur.user_id
		JOIN roles r ON ur.role_id = r.id
		WHERE r.name = 'DONOR' AND u.city = ? AND u.deleted_at IS NULL
		GROUP BY u.id
		ORDER BY total_volume DESC
		LIMIT 10
	`, city).Scan(&rawLeaderboard)

	type LeaderboardResponseItem struct {
		Rank         int     `json:"rank"`
		Name         string  `json:"name"`
		Volume       string  `json:"volume"`
		VolumeLiters float64 `json:"volume_liters"`
		Points       int     `json:"points"`
		Badge        string  `json:"badge"`
		IsUser       bool    `json:"is_user"`
	}
	var result []LeaderboardResponseItem
	for idx, row := range rawLeaderboard {
		badge := "Bronze Partner"
		if row.TotalVolume >= 1000 {
			badge = "Platinum Partner"
		} else if row.TotalVolume >= 500 {
			badge = "Gold Partner"
		} else if row.TotalVolume >= 100 {
			badge = "Silver Partner"
		}

		name := fmt.Sprintf("%s %s", row.FirstName, row.LastName)
		if strings.TrimSpace(name) == "" {
			name = "EcoLoop Partner"
		}

		result = append(result, LeaderboardResponseItem{
			Rank:         idx + 1,
			Name:         name,
			Volume:       fmt.Sprintf("%.0f L", row.TotalVolume),
			VolumeLiters: row.TotalVolume,
			Points:       int(row.TotalVolume * 2),
			Badge:        badge,
			IsUser:       row.ID == userID,
		})
	}

	response.Success(c, http.StatusOK, "Community leaderboard retrieved successfully", result)
}

func (h *CommunityHandler) GetCommunityStream(c *gin.Context) {
	uID, exists := c.Get("UserID")
	if !exists {
		response.Unauthorized(c, "Session not found")
		return
	}
	userID, ok := uID.(uuid.UUID)
	if !ok {
		response.Unauthorized(c, "Invalid user identifier")
		return
	}

	var user entities.User
	if err := h.db.First(&user, "id = ?", userID).Error; err != nil {
		response.InternalServerError(c, err.Error())
		return
	}

	city := user.City
	if city == "" {
		city = "Chennai"
	}

	type StreamRawRow struct {
		ID           uuid.UUID
		ActualVolume float64
		UpdatedAt    time.Time
		FirstName    string
		LastName     string
	}
	var rawStream []StreamRawRow
	h.db.Raw(`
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
		LIMIT 10
	`, city).Scan(&rawStream)

	type StreamResponseItem struct {
		Partner string `json:"partner"`
		Action  string `json:"action"`
		Time    string `json:"time"`
		Impact  string `json:"impact"`
	}
	var streamResult []StreamResponseItem
	for _, row := range rawStream {
		name := fmt.Sprintf("%s %s", row.FirstName, row.LastName)
		if strings.TrimSpace(name) == "" {
			name = "EcoLoop Partner"
		}

		diff := time.Since(row.UpdatedAt)
		timeStr := "Just now"
		if diff.Minutes() >= 1 {
			if diff.Hours() >= 1 {
				if diff.Hours() >= 24 {
					timeStr = fmt.Sprintf("%.0f days ago", diff.Hours()/24)
				} else {
					timeStr = fmt.Sprintf("%.0f hours ago", diff.Hours())
				}
			} else {
				timeStr = fmt.Sprintf("%.0f minutes ago", diff.Minutes())
			}
		}

		streamResult = append(streamResult, StreamResponseItem{
			Partner: name,
			Action:  fmt.Sprintf("completed a %.0fL Grade A UCO deposit", row.ActualVolume),
			Time:    timeStr,
			Impact:  fmt.Sprintf("Saved %.0fL water", row.ActualVolume*1000),
		})
	}

	response.Success(c, http.StatusOK, "Community stream retrieved successfully", streamResult)
}

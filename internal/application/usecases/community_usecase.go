package usecases

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/naren/b2b-backend/internal/domain/repositories"
)

type CommunitySummary struct {
	StreakWeeks        int     `json:"streak_weeks"`
	TotalVolume        float64 `json:"total_volume"`
	Tier               string  `json:"tier"`
	NextTier           string  `json:"next_tier"`
	TargetVolume       float64 `json:"target_volume"`
	ProgressPercentage float64 `json:"progress_percentage"`
	City               string  `json:"city"`
	Rank               int     `json:"rank"`
	TotalPartners      int     `json:"total_partners"`
	CityTotalVolume    float64 `json:"city_total_volume"`
}

type LeaderboardResponseItem struct {
	Rank         int     `json:"rank"`
	Name         string  `json:"name"`
	Volume       string  `json:"volume"`
	VolumeLiters float64 `json:"volume_liters"`
	Points       int     `json:"points"`
	Badge        string  `json:"badge"`
	IsUser       bool    `json:"is_user"`
}

type StreamResponseItem struct {
	Partner string `json:"partner"`
	Action  string `json:"action"`
	Time    string `json:"time"`
	Impact  string `json:"impact"`
}

type CommunityUseCase interface {
	GetCommunitySummary(ctx context.Context, userID uuid.UUID) (*CommunitySummary, error)
	GetCommunityLeaderboard(ctx context.Context, userID uuid.UUID) ([]LeaderboardResponseItem, error)
	GetCommunityStream(ctx context.Context, userID uuid.UUID) ([]StreamResponseItem, error)
}

type communityUseCase struct {
	userRepo      repositories.UserRepository
	pickupRepo    repositories.PickupRequestRepository
	communityRepo repositories.CommunityRepository
}

func NewCommunityUseCase(userRepo repositories.UserRepository, pickupRepo repositories.PickupRequestRepository, communityRepo repositories.CommunityRepository) CommunityUseCase {
	return &communityUseCase{
		userRepo:      userRepo,
		pickupRepo:    pickupRepo,
		communityRepo: communityRepo,
	}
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

func (u *communityUseCase) GetCommunitySummary(ctx context.Context, userID uuid.UUID) (*CommunitySummary, error) {
	user, err := u.userRepo.FindByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	city := user.City
	if city == "" {
		city = "Chennai"
	}

	pickups, err := u.pickupRepo.FindCompletedByDonorID(ctx, userID)
	if err != nil {
		return nil, err
	}

	var totalVolume float64
	weeksMap := make(map[string]bool)
	for _, p := range pickups {
		if p.ActualVolume != nil {
			totalVolume += *p.ActualVolume
		}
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

	ranks, err := u.communityRepo.GetRankRows(ctx, city)
	if err != nil {
		return nil, err
	}

	var cityTotalVolume float64
	myRank := 1
	for idx, r := range ranks {
		cityTotalVolume += r.TotalVolume
		if r.DonorID == userID {
			myRank = idx + 1
		}
	}

	return &CommunitySummary{
		StreakWeeks:        streak,
		TotalVolume:        totalVolume,
		Tier:               tier,
		NextTier:           nextTier,
		TargetVolume:       targetVolume,
		ProgressPercentage: progressPercentage,
		City:               city,
		Rank:               myRank,
		TotalPartners:      len(ranks),
		CityTotalVolume:    cityTotalVolume,
	}, nil
}

func (u *communityUseCase) GetCommunityLeaderboard(ctx context.Context, userID uuid.UUID) ([]LeaderboardResponseItem, error) {
	user, err := u.userRepo.FindByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	city := user.City
	if city == "" {
		city = "Chennai"
	}

	rawLeaderboard, err := u.communityRepo.GetLeaderboard(ctx, city, 10)
	if err != nil {
		return nil, err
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
	return result, nil
}

func (u *communityUseCase) GetCommunityStream(ctx context.Context, userID uuid.UUID) ([]StreamResponseItem, error) {
	user, err := u.userRepo.FindByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	city := user.City
	if city == "" {
		city = "Chennai"
	}

	rawStream, err := u.communityRepo.GetStream(ctx, city, 10)
	if err != nil {
		return nil, err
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

	return streamResult, nil
}

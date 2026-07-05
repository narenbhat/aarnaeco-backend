package usecases

import (
	"gorm.io/gorm"
)

type CommunityUseCase interface {
	// Stubs for Sprint 2
}

type communityUseCase struct {
	db *gorm.DB
}

func NewCommunityUseCase(db *gorm.DB) CommunityUseCase {
	return &communityUseCase{db: db}
}

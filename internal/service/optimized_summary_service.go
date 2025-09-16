package service

import (
	"booking-summary-api/internal/repository"
	"booking-summary-api/models"
	"context"
	"time"
)

type OptimizedSummaryService interface {
	GetBookingSummary(ctx context.Context) (*models.BookingSummary, error)
}

type optimizedSummaryService struct {
	cachedRepo *repository.CachedBookingRepository
}

func NewOptimizedSummaryService(bookingRepo repository.BookingRepository) OptimizedSummaryService {
	cacheDuration := 5 * time.Minute
	cachedRepo := repository.NewCachedBookingRepository(bookingRepo, cacheDuration)
	
	return &optimizedSummaryService{cachedRepo: cachedRepo}
}

func (s *optimizedSummaryService) GetBookingSummary(ctx context.Context) (*models.BookingSummary, error) {
	// Teruskan context ke cached repository
	return s.cachedRepo.GetBookingSummary(ctx)
}
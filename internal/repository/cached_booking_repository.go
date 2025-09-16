package repository

import (
	"booking-summary-api/models"
	"context"
	"fmt"
	"net/http"
	"sync"
	"time"
)

type CachedBookingRepository struct {
	bookingRepo      BookingRepository
	cache            *models.BookingSummary
	cacheMutex       sync.RWMutex
	lastUpdated      time.Time
	cacheDuration    time.Duration
	httpClient       *http.Client
}

func NewCachedBookingRepository(bookingRepo BookingRepository, cacheDuration time.Duration) *CachedBookingRepository {
	return &CachedBookingRepository{
		bookingRepo:   bookingRepo,
		cacheDuration: cacheDuration,
		httpClient: &http.Client{
			Timeout: 15 * time.Second, // Timeout khusus untuk cached repo
		},
	}
}

func (r *CachedBookingRepository) GetBookingSummary(ctx context.Context) (*models.BookingSummary, error) {
	r.cacheMutex.RLock()
	
	// Return cached data if still valid
	if r.cache != nil && time.Since(r.lastUpdated) < r.cacheDuration {
		defer r.cacheMutex.RUnlock()
		return r.cache, nil
	}
	r.cacheMutex.RUnlock()

	// Regenerate cache dengan context
	r.cacheMutex.Lock()
	defer r.cacheMutex.Unlock()

	// Double-check pattern to avoid race condition
	if r.cache != nil && time.Since(r.lastUpdated) < r.cacheDuration {
		return r.cache, nil
	}

	summary, err := r.generateSummary(ctx)
	if err != nil {
		return nil, err
	}

	r.cache = summary
	r.lastUpdated = time.Now()

	return summary, nil
}

func (r *CachedBookingRepository) generateSummary(ctx context.Context) (*models.BookingSummary, error) {
	// Gunakan goroutines untuk parallel fetching dengan context
	var bookings []models.Booking
	var consumptions []models.Consumption
	var err1, err2 error
	var wg sync.WaitGroup

	// Sub-context dengan timeout lebih pendek
	subCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	wg.Add(2)
	
	go func() {
		defer wg.Done()
		bookings, err1 = r.bookingRepo.GetAllBookings(subCtx)
	}()
	
	go func() {
		defer wg.Done()
		consumptions, err2 = r.bookingRepo.GetAllConsumptions(subCtx)
	}()
	
	// Tunggu dengan channel untuk context cancellation
	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		// Both goroutines completed
	case <-subCtx.Done():
		return nil, fmt.Errorf("timeout while fetching data: %v", subCtx.Err())
	}
	
	if err1 != nil {
		return nil, err1
	}
	if err2 != nil {
		return nil, err2
	}

	return calculateSummary(bookings, consumptions), nil
}

// Helper function (harus diimplementasikan)
func calculateSummary(bookings []models.Booking, consumptions []models.Consumption) *models.BookingSummary {
	// Implementasi logic perhitungan summary
	// ... (sama seperti sebelumnya)
	return &models.BookingSummary{}
}
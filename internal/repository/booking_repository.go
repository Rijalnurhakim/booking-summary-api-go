package repository

import (
	"booking-summary-api/models"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type BookingRepository interface {
	GetAllBookings(ctx context.Context) ([]models.Booking, error)
	GetAllConsumptions(ctx context.Context) ([]models.Consumption, error)
}

type bookingRepository struct {
	bookingAPI     string
	consumptionAPI string
	httpClient     *http.Client
}

func NewBookingRepository(bookingAPI, consumptionAPI string) BookingRepository {
	return &bookingRepository{
		bookingAPI:     bookingAPI,
		consumptionAPI: consumptionAPI,
		httpClient: &http.Client{
			Timeout: 30 * time.Second, // Default timeout
		},
	}
}

// Dengan context untuk kontrol timeout yang lebih granular
func (r *bookingRepository) GetAllBookings(ctx context.Context) ([]models.Booking, error) {
	var bookings []models.Booking
	err := r.fetchDataWithContext(ctx, r.bookingAPI, &bookings)
	return bookings, err
}

// Dengan context untuk kontrol timeout yang lebih granular  
func (r *bookingRepository) GetAllConsumptions(ctx context.Context) ([]models.Consumption, error) {
	var consumptions []models.Consumption
	err := r.fetchDataWithContext(ctx, r.consumptionAPI, &consumptions)
	return consumptions, err
}

func (r *bookingRepository) fetchDataWithContext(ctx context.Context, url string, target interface{}) error {
	fmt.Printf("🔍 Fetching data from: %s\n", url)
	
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		fmt.Printf("❌ Failed to create request: %v\n", err)
		return fmt.Errorf("failed to create request: %v", err)
	}

	resp, err := r.httpClient.Do(req)
	if err != nil {
		fmt.Printf("❌ Failed to fetch data: %v\n", err)
		if ctx.Err() == context.DeadlineExceeded {
			return fmt.Errorf("request timeout: %v", err)
		}
		if ctx.Err() == context.Canceled {
			return fmt.Errorf("request canceled: %v", err)
		}
		return fmt.Errorf("failed to fetch data: %v", err)
	}
	defer resp.Body.Close()

	fmt.Printf("📊 Response status: %d %s\n", resp.StatusCode, resp.Status)

	if resp.StatusCode != http.StatusOK {
		fmt.Printf("❌ API returned error status: %d\n", resp.StatusCode)
		return fmt.Errorf("API returned status: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Printf("❌ Failed to read response: %v\n", err)
		return fmt.Errorf("failed to read response: %v", err)
	}

	// ✅ TAMBAH INI: Tampilkan sample response untuk debug
	fmt.Printf("📦 Response body length: %d bytes\n", len(body))
	if len(body) > 0 {
		fmt.Printf("📋 First 200 chars: %s\n", string(body[:min(200, len(body))]))
	}

	err = json.Unmarshal(body, target)
	if err != nil {
		fmt.Printf("❌ Failed to unmarshal JSON: %v\n", err)
		// Tampilkan error yang lebih spesifik
		if jsonError, ok := err.(*json.SyntaxError); ok {
			fmt.Printf("❌ JSON syntax error at offset %d\n", jsonError.Offset)
		}
		return fmt.Errorf("failed to unmarshal data: %v", err)
	}

	// ✅ TAMBAH INI: Log berhasil parsing dan jumlah data
	switch v := target.(type) {
	case *[]models.Booking:
		fmt.Printf("✅ Successfully parsed %d bookings\n", len(*v))
	case *[]models.Consumption:
		fmt.Printf("✅ Successfully parsed %d consumptions\n", len(*v))
	default:
		fmt.Printf("✅ Successfully parsed data\n")
	}

	return nil
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
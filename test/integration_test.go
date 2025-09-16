package test

import (
	"booking-summary-api/internal/handler"
	"booking-summary-api/internal/repository"
	"booking-summary-api/internal/service"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestBookingSummary(t *testing.T) {
	// Setup test
	repo := repository.NewBookingRepository(
		"https://66876cc30bc7155dc017a662.mockapi.io/api/dummy-data/bookingList",
		"https://6686cb5583c983911b03a7f3.mockapi.io/api/dummy-data/masterJenisKonsumsi",
	)
	service := service.NewSummaryService(repo)
	handler := handler.NewSummaryHandler(service)

	// Create test request
	req := httptest.NewRequest("GET", "/api/summary", nil)
	w := httptest.NewRecorder()

	handler.GetSummary(w, req)

	// Check response
	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	fmt.Printf("Test response: %s\n", w.Body.String())
}
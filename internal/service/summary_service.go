package service

import (
	"booking-summary-api/internal/repository"
	"booking-summary-api/models"
	"context"
	"fmt"
)

type SummaryService interface {
	GetBookingSummary(ctx context.Context) (*models.BookingSummary, error)
}

type summaryService struct {
	bookingRepo repository.BookingRepository
}

func NewSummaryService(bookingRepo repository.BookingRepository) SummaryService {
	return &summaryService{bookingRepo: bookingRepo}
}

func (s *summaryService) GetBookingSummary(ctx context.Context) (*models.BookingSummary, error) {
	fmt.Println("Starting to get booking summary...")
	
	bookings, err := s.bookingRepo.GetAllBookings(ctx)
	if err != nil {
		fmt.Printf("Error getting bookings: %v\n", err)
		return nil, err
	}
	fmt.Printf("Got %d bookings\n", len(bookings))

	consumptions, err := s.bookingRepo.GetAllConsumptions(ctx)
	if err != nil {
		fmt.Printf("Error getting consumptions: %v\n", err)
		return nil, err
	}
	fmt.Printf("Got %d consumptions\n", len(consumptions))


	totalBookings := int64(len(bookings))

	roomCounts := make(map[string]int64)
	for _, booking := range bookings {
		roomCounts[booking.RoomName]++
	}

	mostBookedRoom := ""
	maxCount := int64(0)
	for room, count := range roomCounts {
		if count > maxCount {
			maxCount = count
			mostBookedRoom = room
		}
	}

	totalParticipants := 0
	for _, booking := range bookings {
		totalParticipants += booking.Participants 
	}
	averageParticipants := 0.0
	if totalBookings > 0 {
		averageParticipants = float64(totalParticipants) / float64(totalBookings)
	}

	consumptionCounts := make(map[string]int64)
	for _, booking := range bookings {
		for _, consumptionItem := range booking.ListConsumption {
			consumptionCounts[consumptionItem.Name]++
		}
	}

	mostPopularConsumption := ""
	maxConsumptionCount := int64(0)
	for consumption, count := range consumptionCounts {
		if count > maxConsumptionCount {
			maxConsumptionCount = count
			mostPopularConsumption = consumption
		}
	}

	statusCounts := make(map[string]int64)
	for _, booking := range bookings {
		statusCounts[booking.OfficeName]++
	}

	hourCounts := make(map[int]int64)
	for _, booking := range bookings {
		hour := booking.StartTime.Hour()
		hourCounts[hour]++
	}

	summary := &models.BookingSummary{
		TotalBookings:         totalBookings,
		MostBookedRoom:        mostBookedRoom,
		AverageParticipants:   averageParticipants,
		MostPopularConsumption: mostPopularConsumption,
		BookingsByStatus:      statusCounts,
		BookingsByRoom:        roomCounts,
		BookingsByHour:        hourCounts,
	}

	fmt.Printf("Summary generated: %+v\n", summary)
	return summary, nil
}
package service

import (
	"booking-summary-api/internal/repository"
	"booking-summary-api/models"
	"context"
	"fmt"
)

type DashboardService interface {
	GetUnitDashboard(ctx context.Context, month string) (*models.UnitDashboard, error)
	GetRoomUtilization(ctx context.Context, month string) ([]models.RoomUtilization, error)
}

type dashboardService struct {
	bookingRepo repository.BookingRepository
}

func NewDashboardService(bookingRepo repository.BookingRepository) DashboardService {
	return &dashboardService{bookingRepo: bookingRepo}
}

func (s *dashboardService) GetUnitDashboard(ctx context.Context, month string) (*models.UnitDashboard, error) {
	bookings, err := s.bookingRepo.GetAllBookings(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get bookings: %v", err)
	}

	consumptions, err := s.bookingRepo.GetAllConsumptions(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get consumptions: %v", err)
	}

	filteredBookings := s.filterBookingsByMonth(bookings, month)
	fmt.Printf("📊 Found %d bookings for month %s\n", len(filteredBookings), month)

	unitMetrics := s.calculateUnitMetrics(filteredBookings, consumptions)

	return &models.UnitDashboard{
		Period: month,
		Units:  unitMetrics,
	}, nil
}

func (s *dashboardService) GetRoomUtilization(ctx context.Context, month string) ([]models.RoomUtilization, error) {
	return []models.RoomUtilization{}, nil
}

func (s *dashboardService) filterBookingsByMonth(bookings []models.Booking, month string) []models.Booking {
	var filtered []models.Booking
	for _, booking := range bookings {
		if booking.StartTime.Format("2006-01") == month {
			filtered = append(filtered, booking)
		}
	}
	return filtered
}

func (s *dashboardService) calculateUnitMetrics(bookings []models.Booking, consumptions []models.Consumption) []models.UnitMetrics {
	consumptionPrices := make(map[string]float64)
	for _, cons := range consumptions {
		consumptionPrices[cons.Name] = float64(cons.MaxPrice)
	}

	unitMap := make(map[string]*models.UnitMetrics)
	roomMap := make(map[string]map[string]*models.RoomMetrics)

	for _, booking := range bookings {
		if _, exists := unitMap[booking.OfficeName]; !exists {
			unitMap[booking.OfficeName] = &models.UnitMetrics{
				UnitName:         booking.OfficeName,
				TotalConsumption: 0,
				UtilizationRate:  0,
				Rooms:            []models.RoomMetrics{},
			}
			roomMap[booking.OfficeName] = make(map[string]*models.RoomMetrics)
		}

		if _, exists := roomMap[booking.OfficeName][booking.RoomName]; !exists {
			roomMap[booking.OfficeName][booking.RoomName] = &models.RoomMetrics{
				RoomName:           booking.RoomName,
				UtilizationRate:    0,
				TotalConsumption:   0,
				ConsumptionBreakdown: make(map[string]float64),
				BookingCount:       0,
				TotalParticipants:  0,
			}
		}

		room := roomMap[booking.OfficeName][booking.RoomName]
		room.BookingCount++
		room.TotalParticipants += booking.Participants

		bookingConsumption := 0.0
		for _, consItem := range booking.ListConsumption {
			if price, exists := consumptionPrices[consItem.Name]; exists {
				consumptionCost := price * float64(booking.Participants)
				bookingConsumption += consumptionCost
				room.ConsumptionBreakdown[consItem.Name] += consumptionCost
			}
		}

		room.TotalConsumption += bookingConsumption
		unitMap[booking.OfficeName].TotalConsumption += bookingConsumption

		bookingHours := booking.EndTime.Sub(booking.StartTime).Hours()
		room.UtilizationRate += bookingHours / 8.0
	}

	for unitName, unit := range unitMap {
		totalUtilization := 0.0
		totalRooms := len(roomMap[unitName])
		
		for _, room := range roomMap[unitName] {
			if room.BookingCount > 0 {
				room.UtilizationRate = (room.UtilizationRate / float64(room.BookingCount)) * 100
			}
			
			totalUtilization += room.UtilizationRate
			unit.Rooms = append(unit.Rooms, *room)
		}
		
		if totalRooms > 0 {
			unit.UtilizationRate = totalUtilization / float64(totalRooms)
		}
	}

	var result []models.UnitMetrics
	for _, unit := range unitMap {
		result = append(result, *unit)
	}

	return result
}
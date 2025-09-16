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

	// Filter bookings untuk bulan yang diminta
	filteredBookings := s.filterBookingsByMonth(bookings, month)
	fmt.Printf("📊 Found %d bookings for month %s\n", len(filteredBookings), month)

	// Hitung metrics per unit
	unitMetrics := s.calculateUnitMetrics(filteredBookings, consumptions)

	return &models.UnitDashboard{
		Period: month,
		Units:  unitMetrics,
	}, nil
}

func (s *dashboardService) GetRoomUtilization(ctx context.Context, month string) ([]models.RoomUtilization, error) {
	// Implementasi akan ditambah later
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
	// Buat map untuk harga konsumsi
	consumptionPrices := make(map[string]float64)
	for _, cons := range consumptions {
		consumptionPrices[cons.Name] = float64(cons.MaxPrice)
	}

	// Group by unit dan room
	unitMap := make(map[string]*models.UnitMetrics)
	roomMap := make(map[string]map[string]*models.RoomMetrics) // unit -> room -> metrics

	for _, booking := range bookings {
		// Initialize unit jika belum ada
		if _, exists := unitMap[booking.OfficeName]; !exists {
			unitMap[booking.OfficeName] = &models.UnitMetrics{
				UnitName:         booking.OfficeName,
				TotalConsumption: 0,
				UtilizationRate:  0,
				Rooms:            []models.RoomMetrics{},
			}
			roomMap[booking.OfficeName] = make(map[string]*models.RoomMetrics)
		}

		// Initialize room jika belum ada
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

		// Hitung konsumsi untuk booking ini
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

		// Hitung utilization (asumsi: 8 jam kerja per hari)
		bookingHours := booking.EndTime.Sub(booking.StartTime).Hours()
		room.UtilizationRate += bookingHours / 8.0 // Asumsi 8 jam per hari
	}

	// Hitung utilization rate akhir dan konversi ke persentase
	for unitName, unit := range unitMap {
		totalUtilization := 0.0
		totalRooms := len(roomMap[unitName])
		
		for _, room := range roomMap[unitName] {
			// Rata-rata utilization per room
			if room.BookingCount > 0 {
				room.UtilizationRate = (room.UtilizationRate / float64(room.BookingCount)) * 100
			}
			
			totalUtilization += room.UtilizationRate
			unit.Rooms = append(unit.Rooms, *room)
		}
		
		// Rata-rata utilization untuk unit
		if totalRooms > 0 {
			unit.UtilizationRate = totalUtilization / float64(totalRooms)
		}
	}

	// Convert map to slice
	var result []models.UnitMetrics
	for _, unit := range unitMap {
		result = append(result, *unit)
	}

	return result
}
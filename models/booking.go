package models

import (
	"time"
)

type Booking struct {
	ID           string         `json:"id"`
	BookingDate  time.Time      `json:"bookingDate"`
	OfficeName   string         `json:"officeName"`
	StartTime    time.Time      `json:"startTime"`
	EndTime      time.Time      `json:"endTime"`
	ListConsumption []ConsumptionItem `json:"listConsumption"`
	Participants int            `json:"participants"`
	RoomName     string         `json:"roomName"`
}

type ConsumptionItem struct {
	Name string `json:"name"`
}

type Consumption struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	MaxPrice  int       `json:"maxPrice"`
	CreatedAt time.Time `json:"createdAt"`
}

type BookingSummary struct {
	TotalBookings         int64              `json:"total_bookings"`
	MostBookedRoom        string             `json:"most_booked_room"`
	AverageParticipants   float64            `json:"average_participants"`
	MostPopularConsumption string            `json:"most_popular_consumption"`
	BookingsByStatus      map[string]int64   `json:"bookings_by_status"`
	BookingsByRoom        map[string]int64   `json:"bookings_by_room"`
	BookingsByHour        map[int]int64      `json:"bookings_by_hour"`
}
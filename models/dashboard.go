// HAPUS SAJA FILE models/dashboard.go DAN GUNAKAN YANG INI:

package models

type UnitDashboard struct {
	Period string         `json:"period"`
	Units  []UnitMetrics  `json:"units"`
}

type UnitMetrics struct {
	UnitName         string          `json:"unit_name"`
	TotalConsumption float64         `json:"total_consumption"`
	UtilizationRate  float64         `json:"utilization_rate"`
	Rooms            []RoomMetrics   `json:"rooms"`
}

type RoomMetrics struct {
	RoomName           string             `json:"room_name"`
	UtilizationRate    float64            `json:"utilization_rate"`
	TotalConsumption   float64            `json:"total_consumption"`
	ConsumptionBreakdown map[string]float64 `json:"consumption_breakdown"`
	BookingCount       int                `json:"booking_count"`
	TotalParticipants  int                `json:"total_participants"`
}

type RoomUtilization struct {
	RoomName        string  `json:"room_name"`
	UtilizationRate float64 `json:"utilization_rate"`
	TotalHours      float64 `json:"total_hours"`
	BookedHours     float64 `json:"booked_hours"`
}
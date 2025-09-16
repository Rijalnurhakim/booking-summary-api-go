package main

import (
	"booking-summary-api/internal/handler"
	"booking-summary-api/internal/middleware"
	"booking-summary-api/internal/repository"
	"booking-summary-api/internal/service"
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	// Initialize dependencies
	bookingAPI := "https://66876cc30bc7155dc017a662.mockapi.io/api/dummy-data/bookingList"
	consumptionAPI := "https://6686cb5583c983911b03a7f3.mockapi.io/api/dummy-data/masterJenisKonsumsi"
	
	bookingRepo := repository.NewBookingRepository(bookingAPI, consumptionAPI)
	
	// ✅ TAMBAHKAN: Dashboard Service
	summaryService := service.NewSummaryService(bookingRepo)
	dashboardService := service.NewDashboardService(bookingRepo)
	
	summaryHandler := handler.NewSummaryHandler(summaryService)
	dashboardHandler := handler.NewDashboardHandler(dashboardService)

	// Setup HTTP handlers
	http.HandleFunc("/api/summary", summaryHandler.GetSummary)
	http.HandleFunc("/api/dashboard/units", dashboardHandler.GetUnitDashboard) // ✅ ENDPOINT BARU
	http.HandleFunc("/api/dashboard/utilization", dashboardHandler.GetRoomUtilization)

	// ... (debug handlers tetap seperti sebelumnya)

	// Setup server
	server := &http.Server{
		Addr:         ":8080",
		Handler:      middleware.LoggingMiddleware(http.DefaultServeMux),
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start server
	go func() {
		fmt.Printf("🚀 Server running on port %s\n", server.Addr)
		fmt.Printf("📊 API Summary: http://localhost%s/api/summary\n", server.Addr)
		fmt.Printf("📈 Dashboard Units: http://localhost%s/api/dashboard/units?month=2024-01\n", server.Addr)
		fmt.Printf("🔍 Raw Bookings: http://localhost%s/api/debug/raw-bookings\n", server.Addr)
		fmt.Printf("🔍 Raw Consumptions: http://localhost%s/api/debug/raw-consumptions\n", server.Addr)
		
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			fmt.Printf("❌ Server failed: %v\n", err)
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	
	fmt.Println("🛑 Shutting down server...")
	
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	
	if err := server.Shutdown(ctx); err != nil {
		fmt.Printf("❌ Server forced to shutdown: %v\n", err)
	}
	
	fmt.Println("✅ Server exited")
}
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/google/uuid"
)

type createLinkRequest struct {
	BookingID string `json:"bookingId"`
	SlotID    string `json:"slotId"`
	UserID    string `json:"userId"`
}

type createLinkResponse struct {
	ConferenceLink string `json:"conferenceLink"`
}

func main() {
	port := getEnv("CONFERENCE_MOCK_PORT", "8090")
	failureRate := getFloatEnv("CONFERENCE_MOCK_FAILURE_RATE", 0.0)

	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	mux.HandleFunc("/conference-links", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}

		var req createLinkRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid request body", http.StatusBadRequest)
			return
		}

		if req.BookingID == "" || req.SlotID == "" || req.UserID == "" {
			http.Error(w, "bookingId, slotId and userId are required", http.StatusBadRequest)
			return
		}

		// Pseudo-failure for resilience testing
		if failureRate > 0 && shouldFail(req.BookingID, failureRate) {
			http.Error(w, "conference service temporary unavailable", http.StatusServiceUnavailable)
			return
		}

		payload := createLinkResponse{
			ConferenceLink: fmt.Sprintf("https://meet.mock/%s", uuid.New().String()),
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(payload)
	})

	server := &http.Server{
		Addr:              ":" + port,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf("conference-mock started on :%s", port)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("conference-mock failed: %v", err)
	}
}

func shouldFail(seed string, failureRate float64) bool {
	if failureRate <= 0 {
		return false
	}
	if failureRate >= 1 {
		return true
	}

	// Very small hash
	var sum int
	for i := 0; i < len(seed); i++ {
		sum += int(seed[i])
	}
	value := float64(sum%1000) / 1000.0
	return value < failureRate
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getFloatEnv(key string, defaultValue float64) float64 {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	parsed, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return defaultValue
	}
	return parsed
}

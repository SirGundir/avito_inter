package e2e_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var baseURL = getBaseURL()

func getBaseURL() string {
	if v := os.Getenv("E2E_BASE_URL"); v != "" {
		return v
	}
	return "http://localhost:8081"
}

type TokenResponse struct {
	Token string `json:"token"`
}

type RoomResponse struct {
	Room struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	} `json:"room"`
}

type ScheduleResponse struct {
	Schedule struct {
		ID string `json:"id"`
	} `json:"schedule"`
}

type SlotsResponse struct {
	Slots []struct {
		ID     string `json:"id"`
		RoomID string `json:"roomId"`
		Start  string `json:"start"`
	} `json:"slots"`
}

type BookingResponse struct {
	Booking struct {
		ID     string `json:"id"`
		SlotID string `json:"slotId"`
		Status string `json:"status"`
	} `json:"booking"`
}

func TestE2E_FullBookingFlow(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping E2E test in short mode")
	}

	// Step 1: Get admin token
	adminToken := getDummyToken(t, "admin")
	require.NotEmpty(t, adminToken)

	// Step 2: Create room
	roomID := createRoom(t, adminToken, "E2E Test Room", "Test description", 10)
	require.NotEmpty(t, roomID)

	// Step 3: Create schedule
	scheduleID := createSchedule(t, adminToken, roomID, []int{1, 2, 3, 4, 5}, "09:00", "17:00")
	require.NotEmpty(t, scheduleID)

	// Wait for slots to be generated
	time.Sleep(2 * time.Second)

	// Step 4: Get user token
	userToken := getDummyToken(t, "user")
	require.NotEmpty(t, userToken)

	// Step 5: Get available slots
	tomorrow := time.Now().AddDate(0, 0, 1).Format("2006-01-02")
	slots := getAvailableSlots(t, userToken, roomID, tomorrow)
	require.NotEmpty(t, slots, "Should have available slots")

	// Step 6: Create booking
	bookingID := createBooking(t, userToken, slots[0].ID)
	require.NotEmpty(t, bookingID)

	// Step 7: Verify cannot book same slot
	resp := makeRequest(t, "POST", "/bookings/create", userToken, map[string]interface{}{
		"slotId": slots[0].ID,
	})
	defer func() { _ = resp.Body.Close() }()
	assert.Equal(t, http.StatusConflict, resp.StatusCode)

	// Step 8: Get my bookings
	myBookings := getMyBookings(t, userToken)
	assert.NotEmpty(t, myBookings)
	assert.Equal(t, bookingID, myBookings[0].ID)

	// Step 9: Cancel booking
	cancelledBooking := cancelBooking(t, userToken, bookingID)
	assert.Equal(t, "cancelled", cancelledBooking.Status)

	// Step 10: Verify idempotent cancel
	cancelledAgain := cancelBooking(t, userToken, bookingID)
	assert.Equal(t, "cancelled", cancelledAgain.Status)

	// Step 11: Admin can see all bookings
	allBookings := listAllBookings(t, adminToken, 1, 20)
	assert.NotEmpty(t, allBookings)
}

func TestE2E_AdminCannotBook(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping E2E test in short mode")
	}

	adminToken := getDummyToken(t, "admin")

	// Try to create booking as admin
	resp := makeRequest(t, "POST", "/bookings/create", adminToken, map[string]interface{}{
		"slotId": "00000000-0000-0000-0000-000000000001",
	})
	defer func() { _ = resp.Body.Close() }()

	assert.Equal(t, http.StatusForbidden, resp.StatusCode)
}

func TestE2E_UserCannotCreateRoom(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping E2E test in short mode")
	}

	userToken := getDummyToken(t, "user")

	resp := makeRequest(t, "POST", "/rooms/create", userToken, map[string]interface{}{
		"name": "Test Room",
	})
	defer func() { _ = resp.Body.Close() }()

	assert.Equal(t, http.StatusForbidden, resp.StatusCode)
}

func TestE2E_SwaggerEndpoint(t *testing.T) {
	resp, err := http.Get(baseURL + "/swagger")
	require.NoError(t, err)
	defer func() { _ = resp.Body.Close() }()

	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestE2E_HealthCheck(t *testing.T) {
	resp, err := http.Get(baseURL + "/_info")
	require.NoError(t, err)
	defer func() { _ = resp.Body.Close() }()

	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestE2E_AdminBookingsPaginationValidation(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping E2E test in short mode")
	}

	adminToken := getDummyToken(t, "admin")
	require.NotEmpty(t, adminToken)

	resp := makeRequest(t, "GET", "/bookings/list?page=0&pageSize=20", adminToken, nil)
	defer func() { _ = resp.Body.Close() }()
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)

	resp = makeRequest(t, "GET", "/bookings/list?page=1&pageSize=101", adminToken, nil)
	defer func() { _ = resp.Body.Close() }()
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

// Helper functions

func getDummyToken(t *testing.T, role string) string {
	payload := map[string]string{"role": role}
	body, _ := json.Marshal(payload)

	resp, err := http.Post(baseURL+"/dummyLogin", "application/json", bytes.NewBuffer(body))
	require.NoError(t, err)
	defer func() { _ = resp.Body.Close() }()

	require.Equal(t, http.StatusOK, resp.StatusCode)

	var tokenResp TokenResponse
	err = json.NewDecoder(resp.Body).Decode(&tokenResp)
	require.NoError(t, err)

	return tokenResp.Token
}

func createRoom(t *testing.T, token, name, description string, capacity int) string {
	payload := map[string]interface{}{
		"name":        name,
		"description": description,
		"capacity":    capacity,
	}

	resp := makeRequest(t, "POST", "/rooms/create", token, payload)
	defer func() { _ = resp.Body.Close() }()
	require.Equal(t, http.StatusCreated, resp.StatusCode)

	var roomResp RoomResponse
	err := json.NewDecoder(resp.Body).Decode(&roomResp)
	require.NoError(t, err)

	return roomResp.Room.ID
}

func createSchedule(t *testing.T, token, roomID string, daysOfWeek []int, startTime, endTime string) string {
	payload := map[string]interface{}{
		"roomId":     roomID,
		"daysOfWeek": daysOfWeek,
		"startTime":  startTime,
		"endTime":    endTime,
	}

	url := fmt.Sprintf("/rooms/%s/schedule/create", roomID)
	resp := makeRequest(t, "POST", url, token, payload)
	defer func() { _ = resp.Body.Close() }()
	require.Equal(t, http.StatusCreated, resp.StatusCode)

	var schedResp ScheduleResponse
	err := json.NewDecoder(resp.Body).Decode(&schedResp)
	require.NoError(t, err)

	return schedResp.Schedule.ID
}

func getAvailableSlots(t *testing.T, token, roomID, date string) []struct {
	ID     string `json:"id"`
	RoomID string `json:"roomId"`
	Start  string `json:"start"`
} {
	url := fmt.Sprintf("/rooms/%s/slots/list?date=%s", roomID, date)
	resp := makeRequest(t, "GET", url, token, nil)
	defer func() { _ = resp.Body.Close() }()
	require.Equal(t, http.StatusOK, resp.StatusCode)

	var slotsResp SlotsResponse
	err := json.NewDecoder(resp.Body).Decode(&slotsResp)
	require.NoError(t, err)

	return slotsResp.Slots
}

func createBooking(t *testing.T, token, slotID string) string {
	payload := map[string]string{"slotId": slotID}

	resp := makeRequest(t, "POST", "/bookings/create", token, payload)
	defer func() { _ = resp.Body.Close() }()
	require.Equal(t, http.StatusCreated, resp.StatusCode)

	var bookingResp BookingResponse
	err := json.NewDecoder(resp.Body).Decode(&bookingResp)
	require.NoError(t, err)

	return bookingResp.Booking.ID
}

func getMyBookings(t *testing.T, token string) []struct {
	ID     string `json:"id"`
	Status string `json:"status"`
} {
	resp := makeRequest(t, "GET", "/bookings/my", token, nil)
	defer func() { _ = resp.Body.Close() }()
	require.Equal(t, http.StatusOK, resp.StatusCode)

	var result struct {
		Bookings []struct {
			ID     string `json:"id"`
			Status string `json:"status"`
		} `json:"bookings"`
	}
	err := json.NewDecoder(resp.Body).Decode(&result)
	require.NoError(t, err)

	return result.Bookings
}

func cancelBooking(t *testing.T, token, bookingID string) struct {
	ID     string `json:"id"`
	Status string `json:"status"`
} {
	url := fmt.Sprintf("/bookings/%s/cancel", bookingID)
	resp := makeRequest(t, "POST", url, token, nil)
	defer func() { _ = resp.Body.Close() }()
	require.Equal(t, http.StatusOK, resp.StatusCode)

	var result struct {
		Booking struct {
			ID     string `json:"id"`
			Status string `json:"status"`
		} `json:"booking"`
	}
	err := json.NewDecoder(resp.Body).Decode(&result)
	require.NoError(t, err)

	return result.Booking
}

func listAllBookings(t *testing.T, token string, page, pageSize int) []interface{} {
	url := fmt.Sprintf("/bookings/list?page=%d&pageSize=%d", page, pageSize)
	resp := makeRequest(t, "GET", url, token, nil)
	defer func() { _ = resp.Body.Close() }()
	require.Equal(t, http.StatusOK, resp.StatusCode)

	var result struct {
		Bookings []interface{} `json:"bookings"`
	}
	err := json.NewDecoder(resp.Body).Decode(&result)
	require.NoError(t, err)

	return result.Bookings
}

func makeRequest(t *testing.T, method, path, token string, payload interface{}) *http.Response {
	var body *bytes.Buffer
	if payload != nil {
		jsonData, err := json.Marshal(payload)
		require.NoError(t, err)
		body = bytes.NewBuffer(jsonData)
	} else {
		body = bytes.NewBuffer([]byte{})
	}

	req, err := http.NewRequest(method, baseURL+path, body)
	require.NoError(t, err)

	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	require.NoError(t, err)

	return resp
}

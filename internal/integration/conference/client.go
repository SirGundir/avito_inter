package conference

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
)

// Client is an HTTP client for conference-link mock service.
type Client struct {
	baseURL    string
	httpClient *http.Client
}

// NewClient creates conference service client.
func NewClient(baseURL string, timeout time.Duration) *Client {
	if timeout <= 0 {
		timeout = 2 * time.Second
	}

	return &Client{
		baseURL: strings.TrimRight(baseURL, "/"),
		httpClient: &http.Client{
			Timeout: timeout,
		},
	}
}

type createConferenceLinkRequest struct {
	BookingID string `json:"bookingId"`
	SlotID    string `json:"slotId"`
	UserID    string `json:"userId"`
}

type createConferenceLinkResponse struct {
	ConferenceLink string `json:"conferenceLink"`
}

// CreateConferenceLink requests link generation from external conference service.
func (c *Client) CreateConferenceLink(ctx context.Context, bookingID, slotID, userID uuid.UUID) (string, error) {
	reqBody, err := json.Marshal(createConferenceLinkRequest{
		BookingID: bookingID.String(),
		SlotID:    slotID.String(),
		UserID:    userID.String(),
	})
	if err != nil {
		return "", fmt.Errorf("marshal conference request: %w", err)
	}

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		c.baseURL+"/conference-links",
		bytes.NewBuffer(reqBody),
	)
	if err != nil {
		return "", fmt.Errorf("build conference request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("call conference service: %w", err)
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	if resp.StatusCode != http.StatusCreated {
		return "", fmt.Errorf("conference service returned status %d", resp.StatusCode)
	}

	var payload createConferenceLinkResponse
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return "", fmt.Errorf("decode conference response: %w", err)
	}
	if payload.ConferenceLink == "" {
		return "", fmt.Errorf("conference service returned empty link")
	}

	return payload.ConferenceLink, nil
}

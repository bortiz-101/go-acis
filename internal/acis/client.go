// client is responsible for all comms between Go app and real ACIS service
// Gin handler -> ACIS Client -> ACIS

package acis

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/bortiz-101/go-acis/internal/config"
)

// designed to be ACIS specific wrapper around go's http client
type Client struct {
	baseURL    string
	httpClient *http.Client
}

// NewClient creates a new ACIS client
func NewClient(cfg *config.Config) *Client {
	return &Client{
		baseURL: cfg.ACISBaseURL,
		httpClient: &http.Client{
			Timeout: cfg.ACISTimeout,
		},
	}
}

func (c *Client) doJSON(
	ctx context.Context,
	endpoint string,
	payload any,
	result any,
) error {
	return c.postJSON(ctx, c.baseURL+"/"+endpoint, payload, result)
}

func (c *Client) postJSON(ctx context.Context, url string, payload, result any) error {
	// Convert request object into JSON
	requestBody, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("encoding error: %w", err)
	}

	// Prepare POST request to ACIS endpoint
	request, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		url,
		bytes.NewReader(requestBody),
	)
	if err != nil {
		return fmt.Errorf("request creation error: %w", err)
	}

	// Tell ACIS that it is receiving JSON
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Accept", "application/json")

	response, err := c.httpClient.Do(request)
	if err != nil {
		return fmt.Errorf("request execution error: %w", err)
	}

	// Close response body when function returns
	defer func() {
		_ = response.Body.Close()
	}()

	// ACIS includes specific error details in response body
	if response.StatusCode != http.StatusOK {
		errorBody, err := io.ReadAll(response.Body)
		if err != nil {
			return fmt.Errorf("failed to read error response: %w", err)
		}

		return &Error{
			Message: fmt.Sprintf("ACIS returned %s: %s", response.Status, string(errorBody)),
			Code:    "ACIS_ERROR",
		}
	}

	// Decode ACIS response into the supplied struct
	decoder := json.NewDecoder(response.Body)
	err = decoder.Decode(result)
	if err != nil {
		return fmt.Errorf("decoding error: %w", err)
	}

	return nil
}

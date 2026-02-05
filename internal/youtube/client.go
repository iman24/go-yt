package youtube

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
)

const baseURL = "https://www.googleapis.com/youtube/v3/search"

// Client defines the interface for YouTube API operations
type Client interface {
	Search(ctx context.Context, query string) ([]VideoItem, error)
}

// APIClient implements the YouTube API client
type APIClient struct {
	apiKey     string
	maxResults int
	httpClient *http.Client
}

// NewClient creates a new YouTube API client
func NewClient(apiKey string, maxResults int) *APIClient {
	return &APIClient{
		apiKey:     apiKey,
		maxResults: maxResults,
		httpClient: &http.Client{},
	}
}

// Search performs a YouTube video search
func (c *APIClient) Search(ctx context.Context, query string) ([]VideoItem, error) {
	params := url.Values{}
	params.Add("part", "snippet")
	params.Add("q", query)
	params.Add("type", "video")
	params.Add("maxResults", strconv.Itoa(c.maxResults))
	params.Add("key", c.apiKey)

	fullURL := baseURL + "?" + params.Encode()

	req, err := http.NewRequestWithContext(ctx, "GET", fullURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to perform request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API returned %d: %s", resp.StatusCode, string(body))
	}

	var data SearchResponse
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return data.Items, nil
}

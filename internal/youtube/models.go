package youtube

// VideoItem represents a YouTube video from search results
type VideoItem struct {
	ID struct {
		VideoID string `json:"videoId"`
	} `json:"id"`
	Snippet struct {
		Title        string `json:"title"`
		ChannelTitle string `json:"channelTitle"`
	} `json:"snippet"`
}

// SearchResponse represents the YouTube API search response
type SearchResponse struct {
	Items []VideoItem `json:"items"`
}

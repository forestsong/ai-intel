package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

// TwitterAPIFetcher uses twitterapi.io to fetch tweets
type TwitterAPIFetcher struct {
	apiKey  string
	baseURL string
}

// NewTwitterAPIFetcher creates a fetcher with API key from env
func NewTwitterAPIFetcher() *TwitterAPIFetcher {
	return &TwitterAPIFetcher{
		apiKey:  os.Getenv("TWITTERAPI_KEY"),
		baseURL: "https://api.twitterapi.io/v1",
	}
}

// IsConfigured checks if API key is set
func (f *TwitterAPIFetcher) IsConfigured() bool {
	return f.apiKey != ""
}

// FetchUserTweets fetches tweets from a specific user
func (f *TwitterAPIFetcher) FetchUserTweets(username string, count int) ([]Tweet, error) {
	if !f.IsConfigured() {
		return nil, fmt.Errorf("TWITTERAPI_KEY not set. Get free API key at https://twitterapi.io")
	}
	
	url := fmt.Sprintf("%s/user_tweets?user_name=%s&count=%d", f.baseURL, username, count)
	
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}
	
	req.Header.Set("x-api-key", f.apiKey)
	
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != 200 {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API error %d: %s", resp.StatusCode, string(body))
	}
	
	var result struct {
		Tweets []struct {
			ID       string `json:"id"`
			Text     string `json:"text"`
			AuthorID string `json:"author_id"`
			Created  string `json:"created_at"`
		} `json:"tweets"`
	}
	
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}
	
	// Convert to our Tweet format
	tweets := make([]Tweet, len(result.Tweets))
	for i, t := range result.Tweets {
		tweets[i] = Tweet{
			ID:        t.ID,
			Text:      t.Text,
			Author:    username,
			CreatedAt: t.Created,
			URL:       fmt.Sprintf("https://twitter.com/%s/status/%s", username, t.ID),
		}
	}
	
	return tweets, nil
}

// FetchAll fetches from all configured accounts
func (f *TwitterAPIFetcher) FetchAll(accounts []string) ([]Tweet, error) {
	var allTweets []Tweet
	
	for _, account := range accounts {
		fmt.Printf("🐦 Fetching from @%s (API)...\n", account)
		
		tweets, err := f.FetchUserTweets(account, 10)
		if err != nil {
			fmt.Printf("  ⚠️  Error: %v\n", err)
			continue
		}
		
		allTweets = append(allTweets, tweets...)
		fmt.Printf("  ✅ Got %d tweets\n", len(tweets))
		
		time.Sleep(1 * time.Second) // Rate limiting
	}
	
	return allTweets, nil
}

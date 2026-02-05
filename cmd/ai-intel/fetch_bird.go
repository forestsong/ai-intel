package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"
)

// Tweet represents a simplified tweet structure
type Tweet struct {
	ID        string `json:"id"`
	Text      string `json:"text"`
	Author    string `json:"author"`
	CreatedAt string `json:"created_at"`
	URL       string `json:"url"`
}

// Fetcher handles fetching tweets using bird CLI
type Fetcher struct {
	accounts []string
}

// NewFetcher creates a new fetcher with configured accounts
func NewFetcher(accounts []string) *Fetcher {
	return &Fetcher{
		accounts: accounts,
	}
}

// FetchTweets fetches tweets from all configured accounts using bird CLI
func (f *Fetcher) FetchTweets() ([]Tweet, error) {
	var allTweets []Tweet
	
	for _, account := range f.accounts {
		fmt.Printf("🐦 Fetching from @%s...\n", account)
		
		tweets, err := f.fetchFromAccount(account)
		if err != nil {
			fmt.Printf("  ⚠️  Error fetching @%s: %v\n", account, err)
			continue
		}
		
		allTweets = append(allTweets, tweets...)
		fmt.Printf("  ✅ Got %d tweets\n", len(tweets))
		
		// Rate limiting - be nice to the API
		time.Sleep(2 * time.Second)
	}
	
	return allTweets, nil
}

// fetchFromAccount fetches tweets from a single account using bird CLI
func (f *Fetcher) fetchFromAccount(account string) ([]Tweet, error) {
	// Run bird CLI to fetch tweets
	cmd := exec.Command("bird", "user-tweets", "@"+account, "-n", "10", "--json")
	
	output, err := cmd.CombinedOutput()
	if err != nil {
		// Check if it's an auth error
		if strings.Contains(string(output), "auth") || strings.Contains(string(output), "login") {
			return nil, fmt.Errorf("Twitter auth required. Please run 'bird whoami' to check login status")
		}
		return nil, fmt.Errorf("bird CLI failed: %w\nOutput: %s", err, string(output))
	}
	
	// Parse JSON output
	var result struct {
		Tweets []Tweet `json:"tweets"`
	}
	
	if err := json.Unmarshal(output, &result); err != nil {
		// Try parsing as array directly
		var tweets []Tweet
		if err := json.Unmarshal(output, &tweets); err != nil {
			return nil, fmt.Errorf("failed to parse bird output: %w", err)
		}
		return tweets, nil
	}
	
	// Add author to each tweet
	for i := range result.Tweets {
		if result.Tweets[i].Author == "" {
			result.Tweets[i].Author = account
		}
		if result.Tweets[i].URL == "" && result.Tweets[i].ID != "" {
			result.Tweets[i].URL = fmt.Sprintf("https://twitter.com/%s/status/%s", account, result.Tweets[i].ID)
		}
	}
	
	return result.Tweets, nil
}

// FetchWithBird fetches tweets using bird CLI
func FetchWithBird() ([]Tweet, error) {
	// Load config to get accounts
	config, err := LoadConfig()
	if err != nil {
		return nil, fmt.Errorf("failed to load config: %w", err)
	}
	
	fetcher := NewFetcher(config.Accounts)
	return fetcher.FetchTweets()
}

// LoadConfig loads the ai-intel config
func LoadConfig() (*Config, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	
	_ = home + "/.ai-intel/config.yaml" // For future YAML parsing
	
	// For now, return default config if file doesn't exist
	// In production, parse the YAML file
	return &Config{
		Accounts: []string{
			"karpathy",
			"simonw", 
			"paulg",
			"sama",
			"ylecun",
		},
		MaxTweetsPerAccount: 10,
	}, nil
}

// Config holds the application configuration
type Config struct {
	Accounts            []string
	MaxTweetsPerAccount int
}

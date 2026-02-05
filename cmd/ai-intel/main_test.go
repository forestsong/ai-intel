package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadConfig(t *testing.T) {
	// Create temp config file
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.yaml")
	
	configContent := `accounts:
  - elonmusk
  - OpenAI
openai:
  api_key: test-key
  model: gpt-4o-mini
`
	if err := os.WriteFile(configPath, []byte(configContent), 0644); err != nil {
		t.Fatalf("Failed to create test config: %v", err)
	}

	// Test loading
	config, err := LoadConfig(configPath)
	if err != nil {
		t.Fatalf("LoadConfig failed: %v", err)
	}

	if len(config.Accounts) != 2 {
		t.Errorf("Expected 2 accounts, got %d", len(config.Accounts))
	}

	if config.OpenAI.APIKey != "test-key" {
		t.Errorf("Expected API key 'test-key', got '%s'", config.OpenAI.APIKey)
	}
}

func TestFetchTweets(t *testing.T) {
	accounts := []string{"test1", "test2"}
	tweets, err := fetchTweets(accounts)
	
	if err != nil {
		t.Fatalf("fetchTweets failed: %v", err)
	}

	if len(tweets) == 0 {
		t.Error("Expected some tweets, got none")
	}
}

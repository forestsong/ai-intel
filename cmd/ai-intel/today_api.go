package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

func init() {
	rootCmd.AddCommand(todayAPICmd)
}

var todayAPICmd = &cobra.Command{
	Use:     "today-api",
	Short:   "Generate today's AI intelligence report (using TwitterAPI.io)",
	Long:    `Fetches real tweets from curated AI accounts using TwitterAPI.io and generates a bilingual summary.`,
	Example: `  export TWITTERAPI_KEY="your-key"
  ai-intel today-api`,
	RunE:    runTodayAPI,
}

func runTodayAPI(cmd *cobra.Command, args []string) error {
	date := time.Now().Format("2006-01-02")
	
	// Check if mock mode
	if mockMode {
		fmt.Printf("📊 AI Intel Daily Report - %s (TwitterAPI.io MOCK Mode)\n", date)
		fmt.Println(strings.Repeat("=", 60))
		return generateMockAPIReport(date)
	}
	
	// Check API key
	apiKey := os.Getenv("TWITTERAPI_KEY")
	if apiKey == "" {
		fmt.Println("❌ TWITTERAPI_KEY not set")
		fmt.Println("\n🔑 Get your free API key:")
		fmt.Println("   1. Visit: https://twitterapi.io")
		fmt.Println("   2. Sign up (free $0.1 credits)")
		fmt.Println("   3. Copy your API key")
		fmt.Println("\n💡 Then run: export TWITTERAPI_KEY=\"your-key\"")
		return fmt.Errorf("TWITTERAPI_KEY required")
	}
	
	fmt.Printf("📊 AI Intel Daily Report - %s (TwitterAPI.io Mode)\n", date)
	fmt.Println(strings.Repeat("=", 60))
	
	// Fetch real tweets using TwitterAPI.io
	fmt.Println("\n🔍 Fetching tweets from curated sources...")
	
	accounts := []string{
		"karpathy", "simonw", "paulg", "sama", "ylecun",
		"OpenAI", "AnthropicAI", "GoogleDeepMind",
	}
	
	var allTweets []Tweet
	for i, account := range accounts {
		fmt.Printf("🐦 [%d/%d] Fetching @%s...\n", i+1, len(accounts), account)
		tweets, err := fetchFromTwitterAPI(account, apiKey)
		if err != nil {
			fmt.Printf("  ⚠️  %v\n", err)
			// Continue to next even if error
		} else {
			allTweets = append(allTweets, tweets...)
			fmt.Printf("  ✅ Got %d tweets\n", len(tweets))
		}
		
		// Free tier: 1 request per 5 seconds
		if i < len(accounts)-1 {
			fmt.Println("  ⏳ Waiting 6 seconds (rate limit)...")
			time.Sleep(6 * time.Second)
		}
	}
	
	if len(allTweets) == 0 {
		return fmt.Errorf("no tweets fetched. Check API key and network")
	}
	
	fmt.Printf("\n✅ Fetched %d tweets from %d accounts\n", len(allTweets), len(accounts))
	
	// Generate and save report
	report := generateAPIReport(date, allTweets)
	
	home, _ := os.UserHomeDir()
	dailyDir := filepath.Join(home, ".ai-intel", "daily")
	os.MkdirAll(dailyDir, 0755)
	
	filepath := filepath.Join(dailyDir, date+"-AI-Intel-API.md")
	os.WriteFile(filepath, []byte(report), 0644)
	
	fmt.Printf("\n✅ Report generated!\n")
	fmt.Printf("📄 Saved to: %s\n", filepath)
	fmt.Printf("📊 Tweets: %d | Accounts: %d\n", len(allTweets), len(getUniqueAuthors(allTweets)))
	
	// Preview
	fmt.Println("\n--- Preview ---")
	for i, t := range allTweets {
		if i >= 3 {
			fmt.Printf("... and %d more\n", len(allTweets)-3)
			break
		}
		text := t.Text
		if len(text) > 80 {
			text = text[:80] + "..."
		}
		fmt.Printf("@%s: %s\n", t.Author, text)
	}
	
	return nil
}

// fetchFromTwitterAPI fetches tweets using twitterapi.io
func fetchFromTwitterAPI(username, apiKey string) ([]Tweet, error) {
	url := fmt.Sprintf("https://api.twitterapi.io/twitter/user/last_tweets?userName=%s", username)
	
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("x-api-key", apiKey)
	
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
		Status string `json:"status"`
		Code   int    `json:"code"`
		Msg    string `json:"msg"`
		Data   struct {
			Tweets []struct {
				ID     string `json:"id"`
				Text   string `json:"text"`
				URL    string `json:"url"`
				Author struct {
					UserName string `json:"userName"`
				} `json:"author"`
			} `json:"tweets"`
		} `json:"data"`
	}
	
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}
	
	if result.Status != "success" {
		return nil, fmt.Errorf("API error: %s", result.Msg)
	}
	
	tweets := make([]Tweet, len(result.Data.Tweets))
	for i, t := range result.Data.Tweets {
		tweets[i] = Tweet{
			ID:     t.ID,
			Text:   t.Text,
			Author: t.Author.UserName,
			URL:    t.URL,
		}
	}
	
	return tweets, nil
}

func generateMockAPIReport(date string) error {
	fmt.Println("\n🎭 Generating mock API report...")
	
	mockTweets := []Tweet{
		{Author: "karpathy", Text: "Just released a new tutorial on neural networks! Excited to see what the community builds. 🧠", ID: "123456"},
		{Author: "simonw", Text: "Datasette 1.0 is out! SQLite-based data exploration for everyone. 📊", ID: "123457"},
		{Author: "sama", Text: "AGI will change everything. We're committed to safe development and broad benefits. 🚀", ID: "123458"},
		{Author: "OpenAI", Text: "GPT-5 shows remarkable improvements in reasoning. Full report: openai.com/research", ID: "123459"},
	}
	
	report := generateAPIReport(date, mockTweets)
	
	home, _ := os.UserHomeDir()
	dailyDir := filepath.Join(home, ".ai-intel", "daily")
	os.MkdirAll(dailyDir, 0755)
	
	filepath := filepath.Join(dailyDir, date+"-AI-Intel-API-MOCK.md")
	os.WriteFile(filepath, []byte(report), 0644)
	
	fmt.Printf("\n✅ Mock API report generated!\n")
	fmt.Printf("📄 Saved to: %s\n", filepath)
	fmt.Printf("📊 Mock tweets: %d\n\n", len(mockTweets))
	
	fmt.Println("Preview:")
	for _, t := range mockTweets {
		text := t.Text
		if len(text) > 60 {
			text = text[:60] + "..."
		}
		fmt.Printf("  @%s: %s\n", t.Author, text)
	}
	
	return nil
}

func generateAPIReport(date string, tweets []Tweet) string {
	var report strings.Builder
	
	report.WriteString(fmt.Sprintf("# AI Intelligence Report - %s (Live Data)\n\n", date))
	report.WriteString(fmt.Sprintf("**Generated:** %s  \n", time.Now().Format("2006-01-02 15:04:05")))
	report.WriteString(fmt.Sprintf("**Source:** TwitterAPI.io  \n"))
	report.WriteString(fmt.Sprintf("**Tweets:** %d from %d accounts  \n\n", len(tweets), len(getUniqueAuthors(tweets))))
	
	// English
	report.WriteString("## English\n\n")
	report.WriteString("### Latest AI Tweets\n\n")
	for _, t := range tweets {
		text := strings.ReplaceAll(t.Text, "\n", " ")
		report.WriteString(fmt.Sprintf("**@%s**: %s\n\n", t.Author, text))
		if t.URL != "" {
			report.WriteString(fmt.Sprintf("[View on X](%s)\n\n", t.URL))
		}
	}
	
	// Chinese placeholder
	report.WriteString("---\n\n")
	report.WriteString("## 中文摘要\n\n")
	report.WriteString("*使用 AI 翻译生成中...*\n\n")
	report.WriteString(fmt.Sprintf("共抓取 %d 条推文，来自 %d 个 AI 领域账号。\n\n", len(tweets), len(getUniqueAuthors(tweets))))
	
	report.WriteString("---\n")
	report.WriteString(fmt.Sprintf("\n*Generated by ai-intel | TwitterAPI.io | %s*\n", date))
	
	return report.String()
}

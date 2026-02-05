package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

func init() {
	rootCmd.AddCommand(todayBirdCmd)
}

var todayBirdCmd = &cobra.Command{
	Use:     "today-real",
	Short:   "Generate today's AI intelligence report (using real Twitter data)",
	Long:    `Fetches real tweets from curated AI accounts using bird CLI and generates a summary.`,
	Example: `  ai-intel today-real`,
	RunE:    runTodayReal,
}

func runTodayReal(cmd *cobra.Command, args []string) error {
	date := time.Now().Format("2006-01-02")
	
	fmt.Printf("📊 AI Intel Daily Report - %s (Real Data Mode)\n", date)
	fmt.Println(strings.Repeat("=", 60))
	
	// Fetch real tweets using bird
	fmt.Println("\n🔍 Fetching tweets from curated sources...")
	tweets, err := FetchWithBird()
	if err != nil {
		fmt.Printf("\n❌ Error fetching tweets: %v\n", err)
		fmt.Println("\n💡 Tips:")
		fmt.Println("   1. Make sure bird CLI is installed: npm install -g @steipete/bird")
		fmt.Println("   2. Login to Twitter/X in your browser (Safari/Chrome)")
		fmt.Println("   3. Run 'bird whoami' to verify authentication")
		fmt.Println("   4. If issues persist, try: bird query-ids --fresh")
		return err
	}
	
	if len(tweets) == 0 {
		fmt.Println("\n⚠️  No tweets fetched. Possible causes:")
		fmt.Println("   - Twitter/X authentication issues")
		fmt.Println("   - Rate limiting")
		fmt.Println("   - Network issues")
		return fmt.Errorf("no tweets retrieved")
	}
	
	fmt.Printf("\n✅ Fetched %d tweets from %d accounts\n", len(tweets), len(getUniqueAuthors(tweets)))
	
	// Generate summary
	fmt.Println("\n🤖 Generating summary...")
	report := generateRealReport(date, tweets)
	
	// Save to file
	home, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("failed to get home directory: %w", err)
	}
	
	dailyDir := filepath.Join(home, ".ai-intel", "daily")
	if err := os.MkdirAll(dailyDir, 0755); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}
	
	filepath := filepath.Join(dailyDir, date+"-AI-Intel-Real.md")
	if err := os.WriteFile(filepath, []byte(report), 0644); err != nil {
		return fmt.Errorf("failed to write report: %w", err)
	}
	
	fmt.Printf("\n✅ Real AI intelligence report generated!\n")
	fmt.Printf("📄 Saved to: %s\n", filepath)
	fmt.Printf("📊 Tweets analyzed: %d | Authors: %d\n", len(tweets), len(getUniqueAuthors(tweets)))
	
	// Preview
	fmt.Println("\n--- Preview ---")
	preview := generatePreview(tweets)
	fmt.Println(preview)
	
	return nil
}

func getUniqueAuthors(tweets []Tweet) []string {
	authorMap := make(map[string]bool)
	for _, t := range tweets {
		authorMap[t.Author] = true
	}
	
	authors := make([]string, 0, len(authorMap))
	for a := range authorMap {
		authors = append(authors, a)
	}
	return authors
}

func generatePreview(tweets []Tweet) string {
	if len(tweets) == 0 {
		return "No tweets to preview"
	}
	
	// Show first 3 tweets
	var preview strings.Builder
	preview.WriteString("Sample tweets:\n")
	
	for i, t := range tweets {
		if i >= 3 {
			break
		}
		text := t.Text
		if len(text) > 80 {
			text = text[:80] + "..."
		}
		preview.WriteString(fmt.Sprintf("  @%s: %s\n", t.Author, text))
	}
	
	if len(tweets) > 3 {
		preview.WriteString(fmt.Sprintf("  ... and %d more\n", len(tweets)-3))
	}
	
	return preview.String()
}

func generateRealReport(date string, tweets []Tweet) string {
	var report strings.Builder
	
	// Header
	report.WriteString(fmt.Sprintf("# AI Intelligence Report - %s\n\n", date))
	report.WriteString(fmt.Sprintf("**Generated:** %s  \n", time.Now().Format("2006-01-02 15:04:05")))
	report.WriteString(fmt.Sprintf("**Sources:** %d tweets from %d accounts  \n\n", len(tweets), len(getUniqueAuthors(tweets))))
	
	// English section
	report.WriteString("## English\n\n")
	report.WriteString("### Key Developments\n\n")
	
	// Group tweets by author for summary
	authorTweets := make(map[string][]Tweet)
	for _, t := range tweets {
		authorTweets[t.Author] = append(authorTweets[t.Author], t)
	}
	
	// Generate simple summary based on authors
	for author, ts := range authorTweets {
		if len(ts) > 0 {
			report.WriteString(fmt.Sprintf("- **@%s**: %d new tweets\n", author, len(ts)))
		}
	}
	
	report.WriteString("\n### Notable Tweets\n\n")
	for _, t := range tweets {
		text := strings.ReplaceAll(t.Text, "\n", " ")
		report.WriteString(fmt.Sprintf("- **@%s**: %s\n", t.Author, text))
		if t.URL != "" {
			report.WriteString(fmt.Sprintf("  - [Link](%s)\n", t.URL))
		}
		report.WriteString("\n")
	}
	
	// Chinese section (placeholder for now - would use AI translation)
	report.WriteString("---\n\n")
	report.WriteString("## 中文\n\n")
	report.WriteString("### 重要进展\n\n")
	report.WriteString("*从 Twitter/X 抓取的最新 AI 相关推文*\n\n")
	report.WriteString("### 值得关注的动态\n\n")
	for _, t := range tweets {
		text := strings.ReplaceAll(t.Text, "\n", " ")
		if len(text) > 100 {
			text = text[:100] + "..."
		}
		report.WriteString(fmt.Sprintf("- **@%s**: %s [原文]\n", t.Author, text))
	}
	
	report.WriteString("\n---\n")
	report.WriteString(fmt.Sprintf("\n*Generated by ai-intel CLI using bird | %s*\n", date))
	
	return report.String()
}

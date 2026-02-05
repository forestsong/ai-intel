package cmd

import (
	"fmt"
	"os"
	"time"

	"github.com/spf13/cobra"
	"ai-intel/obsidian"
	"ai-intel/intelligence"
)

var syncCmd = &cobra.Command{
	Use:   "sync-to-obsidian",
	Short: "Sync AI intelligence to Obsidian vault",
	Long: `Synchronizes daily and weekly AI intelligence reports to the Obsidian vault.
	
Examples:
  ai-intel sync-to-obsidian              # Sync today's report
  ai-intel sync-to-obsidian --date 2024-01-15  # Sync specific date
  ai-intel sync-to-obsidian --weekly     # Sync weekly summary instead`,
	RunE: runSync,
}

var (
	syncDate   string
	syncWeekly bool
	forceSync  bool
)

func init() {
	rootCmd.AddCommand(syncCmd)
	
	syncCmd.Flags().StringVar(&syncDate, "date", "", "Date to sync (YYYY-MM-DD format, defaults to today)")
	syncCmd.Flags().BoolVar(&syncWeekly, "weekly", false, "Sync weekly summary instead of daily")
	syncCmd.Flags().BoolVar(&forceSync, "force", false, "Overwrite existing files")
}

func runSync(cmd *cobra.Command, args []string) error {
	// Determine date
	date := syncDate
	if date == "" {
		date = time.Now().Format("2006-01-02")
	}
	
	// Parse date for validation
	parsedDate, err := time.Parse("2006-01-02", date)
	if err != nil {
		return fmt.Errorf("invalid date format, expected YYYY-MM-DD: %w", err)
	}
	
	if syncWeekly {
		return syncWeeklyReport(parsedDate)
	}
	
	return syncDailyReport(parsedDate)
}

func syncDailyReport(date time.Time) error {
	dateStr := date.Format("2006-01-02")
	
	fmt.Printf("📡 Syncing daily intelligence for %s...\n", dateStr)
	
	// Check if report already exists
	reportPath := obsidian.GetDailyReportPath(dateStr)
	if _, err := os.Stat(reportPath); err == nil && !forceSync {
		return fmt.Errorf("report already exists at %s (use --force to overwrite)", reportPath)
	}
	
	// Fetch intelligence data
	fetcher := intelligence.NewFetcher()
	intel, err := fetcher.FetchDaily(date)
	if err != nil {
		return fmt.Errorf("failed to fetch intelligence: %w", err)
	}
	
	// Create Obsidian writer
	writer, err := obsidian.NewObsidianWriter("templates")
	if err != nil {
		return fmt.Errorf("failed to initialize Obsidian writer: %w", err)
	}
	
	// Write report
	path, err := writer.WriteDailyReport(intel)
	if err != nil {
		return fmt.Errorf("failed to write report: %w", err)
	}
	
	fmt.Printf("✅ Daily report synced to: %s\n", path)
	fmt.Printf("📊 Insights: %d | Categories: %d\n", len(intel.KeyInsights), len(intel.Categories))
	
	return nil
}

func syncWeeklyReport(date time.Time) error {
	// Calculate week boundaries (Sunday to Saturday)
	weekday := date.Weekday()
	daysSinceSunday := int(weekday)
	weekStart := date.AddDate(0, 0, -daysSinceSunday)
	weekEnd := weekStart.AddDate(0, 0, 6)
	
	weekStartStr := weekStart.Format("2006-01-02")
	weekEndStr := weekEnd.Format("2006-01-02")
	
	fmt.Printf("📡 Syncing weekly summary for %s to %s...\n", weekStartStr, weekEndStr)
	
	// Check if report already exists
	reportPath := obsidian.GetWeeklyReportPath(weekStartStr, weekEndStr)
	if _, err := os.Stat(reportPath); err == nil && !forceSync {
		return fmt.Errorf("report already exists at %s (use --force to overwrite)", reportPath)
	}
	
	// Fetch weekly intelligence
	fetcher := intelligence.NewFetcher()
	intel, err := fetcher.FetchWeekly(weekStart, weekEnd)
	if err != nil {
		return fmt.Errorf("failed to fetch weekly intelligence: %w", err)
	}
	
	// Create Obsidian writer
	writer, err := obsidian.NewObsidianWriter("templates")
	if err != nil {
		return fmt.Errorf("failed to initialize Obsidian writer: %w", err)
	}
	
	// Write report
	path, err := writer.WriteWeeklyReport(intel)
	if err != nil {
		return fmt.Errorf("failed to write weekly report: %w", err)
	}
	
	fmt.Printf("✅ Weekly report synced to: %s\n", path)
	fmt.Printf("📊 Total insights: %d | Daily reports: %d\n", intel.TotalInsightCount, intel.DailyReportCount)
	
	return nil
}

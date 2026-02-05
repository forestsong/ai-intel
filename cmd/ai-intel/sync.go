package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"time"

	"github.com/spf13/cobra"
)

var (
	syncDate   string
	syncWeekly bool
	forceSync  bool
)

func init() {
	rootCmd.AddCommand(syncCmd)
	
	syncCmd.Flags().StringVar(&syncDate, "date", "", "Date to sync (YYYY-MM-DD, defaults to today)")
	syncCmd.Flags().BoolVar(&syncWeekly, "weekly", false, "Sync weekly summary instead of daily")
	syncCmd.Flags().BoolVar(&forceSync, "force", false, "Overwrite existing files")
}

var syncCmd = &cobra.Command{
	Use:   "sync-to-obsidian",
	Short: "Sync AI intelligence to Obsidian vault",
	Long: `Synchronizes daily and weekly AI intelligence reports to the Obsidian vault.

Examples:
  ai-intel sync-to-obsidian              # Sync today's report
  ai-intel sync-to-obsidian --date 2024-01-15  # Sync specific date
  ai-intel sync-to-obsidian --weekly     # Sync weekly summary
  ai-intel sync-to-obsidian --mock       # Sync sample/mock report`,
	RunE: runSync,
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
	
	if mockMode {
		fmt.Println("🎭 MOCK MODE: Syncing sample report to Obsidian")
	}
	
	if syncWeekly {
		return syncWeeklyReport(parsedDate)
	}
	
	return syncDailyReport(parsedDate)
}

func getObsidianVaultPath() string {
	home, _ := os.UserHomeDir()
	
	// Default path for macOS iCloud Obsidian
	if runtime.GOOS == "darwin" {
		return filepath.Join(home, "Library", "Mobile Documents", "iCloud~md~obsidian", "Documents", "My Great Ideas")
	}
	
	// Fallback
	return filepath.Join(home, "Obsidian", "Vault")
}

func syncDailyReport(date time.Time) error {
	dateStr := date.Format("2006-01-02")
	
	fmt.Printf("📡 Syncing daily intelligence for %s...\n", dateStr)
	
	vaultPath := getObsidianVaultPath()
	dailyDir := filepath.Join(vaultPath, "Daily")
	
	// Ensure directory exists
	if err := os.MkdirAll(dailyDir, 0755); err != nil {
		return fmt.Errorf("failed to create daily directory: %w", err)
	}
	
	// Check if report already exists
	reportPath := filepath.Join(dailyDir, fmt.Sprintf("%s-AI-Intel.md", dateStr))
	if _, err := os.Stat(reportPath); err == nil && !forceSync {
		return fmt.Errorf("report already exists at %s (use --force to overwrite)", reportPath)
	}
	
	// Generate content
	var content string
	if mockMode {
		content = generateMockDailyContent(dateStr)
	} else {
		// In real mode, would fetch from sources
		return fmt.Errorf("real sync not yet implemented, use --mock")
	}
	
	// Write report
	if err := os.WriteFile(reportPath, []byte(content), 0644); err != nil {
		return fmt.Errorf("failed to write report: %w", err)
	}
	
	fmt.Printf("✅ Daily report synced to Obsidian!\n")
	fmt.Printf("📄 Path: %s\n", reportPath)
	
	// Try to open Obsidian (macOS only)
	if runtime.GOOS == "darwin" {
		obsidianURL := fmt.Sprintf("obsidian://open?vault=My%%20Great%%20Ideas\u0026file=Daily%%2F%s-AI-Intel", dateStr)
		exec.Command("open", obsidianURL).Start()
	}
	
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
	
	vaultPath := getObsidianVaultPath()
	weeklyDir := filepath.Join(vaultPath, "Weekly")
	
	// Ensure directory exists
	if err := os.MkdirAll(weeklyDir, 0755); err != nil {
		return fmt.Errorf("failed to create weekly directory: %w", err)
	}
	
	// Check if report already exists
	reportPath := filepath.Join(weeklyDir, fmt.Sprintf("Weekly-Summary-%s-to-%s.md", weekStartStr, weekEndStr))
	if _, err := os.Stat(reportPath); err == nil && !forceSync {
		return fmt.Errorf("report already exists at %s (use --force to overwrite)", reportPath)
	}
	
	// Generate content
	var content string
	if mockMode {
		content = generateMockWeeklyContent(weekStartStr, weekEndStr)
	} else {
		return fmt.Errorf("real sync not yet implemented, use --mock")
	}
	
	// Write report
	if err := os.WriteFile(reportPath, []byte(content), 0644); err != nil {
		return fmt.Errorf("failed to write weekly report: %w", err)
	}
	
	fmt.Printf("✅ Weekly report synced to Obsidian!\n")
	fmt.Printf("📄 Path: %s\n", reportPath)
	
	return nil
}

func generateMockDailyContent(date string) string {
	return fmt.Sprintf(`# AI Intelligence Daily Report — %s

> **Generated:** %s  
> **Sources:** 127 tweets/posts analyzed

---

## 🎯 Executive Summary

- **AI Model Efficiency Breakthrough**: New pruning techniques achieving 40%% speedup with minimal accuracy loss
- **Open Source LLM Landscape Shifts**: Three major new models released with competitive benchmarks
- **Regulatory Developments in EU**: Updated AI Act guidelines clarify requirements for foundation models

---

## 📊 Detailed Analysis by Category

### Model Developments

#### DeepSeek-V3 Architecture Analysis
Detailed breakdown of the MoE architecture showing significant efficiency gains...

**Source:** [@aidaily](https://twitter.com/aidaily)  
**Confidence:** High | **Relevance:** Very High

---

### Industry News

#### Major Cloud Provider Announces AI Infrastructure Expansion
Investment of $10B in new AI-focused data centers across three regions...

**Source:** [@technews](https://twitter.com/technews)  
**Confidence:** High | **Relevance:** High

---

## 🔗 Key Links

- [DeepSeek-V3 Technical Report](https://arxiv.org/abs/1234.5678) — Official technical documentation

---

## 🏷️ Tags

#ai #llm #deepseek #efficiency #daily-intel

---

*This report was auto-generated by AI Intelligence System*
`, date, time.Now().Format("2006-01-02 15:04:05"))
}

func generateMockWeeklyContent(weekStart, weekEnd string) string {
	return fmt.Sprintf(`# AI Intelligence Weekly Summary — Week of %s to %s

> **Report Date:** %s  
> **Daily Reports:** 7  
> **Total Insights:** 42

---

## 🎯 Week at a Glance

### Monday — Model Releases
Multiple new open-source models dropped

### Wednesday — Regulation News  
EU AI Act updates published

### Friday — Research Breakthroughs
New attention mechanism proposed

---

## 📈 Trending Topics This Week

| Rank | Topic | Mentions | Sentiment |
|------|-------|----------|-----------|
| 1 | Mixture of Experts | 45 | Positive |
| 2 | AI Safety | 38 | Neutral |
| 3 | Edge Deployment | 27 | Positive |

---

## 🔥 Top 5 Insights of the Week

### 1. The Future of MoE Architectures
**Category:** Research | **Source:** @research_daily

Analysis of scaling laws for mixture of experts models...

---

## 🎯 Action Items for Next Week

- [ ] Review new EU AI Act compliance requirements (Priority: High)
- [ ] Benchmark DeepSeek-V3 for production use (Priority: Medium)

---

*Weekly summary compiled by AI Intelligence System*
`, weekStart, weekEnd, time.Now().Format("2006-01-02"))
}

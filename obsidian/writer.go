package obsidian

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"text/template"
	"time"
)

const (
	// ObsidianVaultPath is the path to the Obsidian vault
	ObsidianVaultPath = "~/Library/Mobile Documents/iCloud~md~obsidian/Documents/My Great Ideas"
	
	// DailyDir is the subdirectory for daily reports
	DailyDir = "Daily"
	
	// WeeklyDir is the subdirectory for weekly reports
	WeeklyDir = "Weekly"
)

// DailyIntel represents a single day's AI intelligence data
type DailyIntel struct {
	Date          string
	GeneratedAt   string
	SourceCount   int
	KeyInsights   []KeyInsight
	Categories    []Category
	KeyLinks      []Link
	Tags          []string
	RawNotes      string
	LastUpdated   string
}

// KeyInsight represents a single key insight
type KeyInsight struct {
	Title   string
	Summary string
}

// Category represents a category of insights
type Category struct {
	Name     string
	Insights []Insight
}

// Insight represents a detailed insight
type Insight struct {
	Title       string
	Content     string
	SourceAuthor string
	SourceURL   string
	Confidence  string
	Relevance   string
}

// Link represents a key link
type Link struct {
	Title       string
	URL         string
	Description string
}

// WeeklyIntel represents a weekly summary
type WeeklyIntel struct {
	WeekStart         string
	WeekEnd           string
	Date              string
	DailyReportCount  int
	TotalInsightCount int
	WeeklyHighlights  []DailyHighlight
	TrendingTopics    []TrendingTopic
	TopInsights       []TopInsight
	CategorySummaries []CategorySummary
	NotableSources    []Source
	ActionItems       []ActionItem
	AllTags           []string
	DailyReportLinks  []DailyReportLink
	CompiledAt        string
	NextReportDate    string
}

// Supporting types for WeeklyIntel
type DailyHighlight struct {
	Day     string
	Theme   string
	Summary string
}

type TrendingTopic struct {
	Rank      int
	Name      string
	Mentions  int
	Sentiment string
}

type TopInsight struct {
	Number     int
	Title      string
	Category   string
	Source     string
	Content    string
	SourceURL  string
}

type CategorySummary struct {
	Name         string
	InsightCount int
	Summary      string
	Developments []string
}

type Source struct {
	Handle      string
	ProfileURL  string
	Description string
	InsightCount int
}

type ActionItem struct {
	Description string
	Priority    string
}

type DailyReportLink struct {
	Date         string
	FormattedDate string
	Theme        string
}

// ObsidianWriter handles writing intelligence reports to Obsidian
type ObsidianWriter struct {
	vaultPath      string
	dailyTemplate  *template.Template
	weeklyTemplate *template.Template
}

// NewObsidianWriter creates a new Obsidian writer
func NewObsidianWriter(templateDir string) (*ObsidianWriter, error) {
	// Expand home directory
	vaultPath := expandPath(ObsidianVaultPath)
	
	// Load templates
	dailyTpl, err := template.ParseFiles(filepath.Join(templateDir, "daily-intel.md.tpl"))
	if err != nil {
		return nil, fmt.Errorf("failed to parse daily template: %w", err)
	}
	
	weeklyTpl, err := template.ParseFiles(filepath.Join(templateDir, "weekly-intel.md.tpl"))
	if err != nil {
		return nil, fmt.Errorf("failed to parse weekly template: %w", err)
	}
	
	return &ObsidianWriter{
		vaultPath:      vaultPath,
		dailyTemplate:  dailyTpl,
		weeklyTemplate: weeklyTpl,
	}, nil
}

// WriteDailyReport writes a daily intelligence report
func (w *ObsidianWriter) WriteDailyReport(intel *DailyIntel) (string, error) {
	// Ensure directory exists
	dailyDir := filepath.Join(w.vaultPath, DailyDir)
	if err := os.MkdirAll(dailyDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create daily directory: %w", err)
	}
	
	// Generate filename
	filename := fmt.Sprintf("%s-AI-Intel.md", intel.Date)
	filepath := filepath.Join(dailyDir, filename)
	
	// Execute template
	file, err := os.Create(filepath)
	if err != nil {
		return "", fmt.Errorf("failed to create file: %w", err)
	}
	defer file.Close()
	
	if err := w.dailyTemplate.Execute(file, intel); err != nil {
		return "", fmt.Errorf("failed to execute template: %w", err)
	}
	
	return filepath, nil
}

// WriteWeeklyReport writes a weekly summary report
func (w *ObsidianWriter) WriteWeeklyReport(intel *WeeklyIntel) (string, error) {
	// Ensure directory exists
	weeklyDir := filepath.Join(w.vaultPath, WeeklyDir)
	if err := os.MkdirAll(weeklyDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create weekly directory: %w", err)
	}
	
	// Generate filename
	filename := fmt.Sprintf("Weekly-Summary-%s-to-%s.md", intel.WeekStart, intel.WeekEnd)
	filepath := filepath.Join(weeklyDir, filename)
	
	// Execute template
	file, err := os.Create(filepath)
	if err != nil {
		return "", fmt.Errorf("failed to create file: %w", err)
	}
	defer file.Close()
	
	if err := w.weeklyTemplate.Execute(file, intel); err != nil {
		return "", fmt.Errorf("failed to execute template: %w", err)
	}
	
	return filepath, nil
}

// expandPath expands the ~ in a path to the home directory
func expandPath(path string) string {
	if strings.HasPrefix(path, "~/") {
		home, _ := os.UserHomeDir()
		return filepath.Join(home, path[2:])
	}
	return path
}

// GetDailyReportPath returns the expected path for a daily report
func GetDailyReportPath(date string) string {
	vaultPath := expandPath(ObsidianVaultPath)
	return filepath.Join(vaultPath, DailyDir, fmt.Sprintf("%s-AI-Intel.md", date))
}

// GetWeeklyReportPath returns the expected path for a weekly report
func GetWeeklyReportPath(weekStart, weekEnd string) string {
	vaultPath := expandPath(ObsidianVaultPath)
	return filepath.Join(vaultPath, WeeklyDir, fmt.Sprintf("Weekly-Summary-%s-to-%s.md", weekStart, weekEnd))
}

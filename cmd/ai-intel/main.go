package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var (
	// Global flags
	mockMode bool
)

var rootCmd = &cobra.Command{
	Use:   "ai-intel",
	Short: "AI Intelligence CLI - Curated AI insights from top Twitter accounts",
	Long: `AI Intelligence CLI aggregates and summarizes AI-related content from curated Twitter/X accounts.

Commands:
  today              Generate daily AI intelligence report
  week               Generate weekly AI intelligence summary  
  sync-to-obsidian   Sync reports to Obsidian vault
  config             Show configuration and sources

Use --mock flag to generate sample reports without API calls.`,
}

func init() {
	rootCmd.PersistentFlags().BoolVar(&mockMode, "mock", false, "Use mock data (no API calls)")
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

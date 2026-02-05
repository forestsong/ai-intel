package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
	"gopkg.in/yaml.v3"
)

func init() {
	rootCmd.AddCommand(configCmd)
}

var configCmd = &cobra.Command{
	Use:   "config",
	Short: "Show configuration and sources",
	Long:  `Displays the current configuration including monitored Twitter accounts and settings.`,
	RunE:  runConfig,
}

// SourcesConfig represents the sources.yaml structure
type SourcesConfig struct {
	Sources struct {
		Twitter []TwitterAccount `yaml:"twitter"`
	} `yaml:"sources"`
	Settings struct {
		MaxTweetsPerAccount int      `yaml:"max_tweets_per_account"`
		Categories          []string `yaml:"categories"`
	} `yaml:"settings"`
}

type TwitterAccount struct {
	Handle      string   `yaml:"handle"`
	Name        string   `yaml:"name"`
	Description string   `yaml:"description"`
	Priority    string   `yaml:"priority"`
	Categories  []string `yaml:"categories"`
}

func runConfig(cmd *cobra.Command, args []string) error {
	fmt.Println("⚙️  AI-Intel Configuration")
	fmt.Println("=" + string(make([]byte, 50)))
	fmt.Println()
	
	// Show config paths
	home, _ := os.UserHomeDir()
	configDir := filepath.Join(home, ".ai-intel")
	
	fmt.Println("📁 Configuration Paths:")
	fmt.Printf("   Config dir:  %s\n", configDir)
	fmt.Printf("   Daily reports: %s\n", filepath.Join(configDir, "daily"))
	fmt.Printf("   Weekly reports: %s\n", filepath.Join(configDir, "weekly"))
	fmt.Println()
	
	// Load and display sources
	sourcesPath := filepath.Join("config", "sources.yaml")
	if _, err := os.Stat(sourcesPath); os.IsNotExist(err) {
		// Try embedded sources
		fmt.Println("📡 Monitored Sources (Embedded):")
		printEmbeddedSources()
	} else {
		fmt.Println("📡 Monitored Sources:")
		data, err := os.ReadFile(sourcesPath)
		if err != nil {
			return fmt.Errorf("failed to read sources: %w", err)
		}
		
		var config SourcesConfig
		if err := yaml.Unmarshal(data, &config); err != nil {
			return fmt.Errorf("failed to parse sources: %w", err)
		}
		
		printSources(config)
	}
	
	fmt.Println()
	fmt.Println("💡 Tips:")
	fmt.Println("   • Use --mock flag to test without API calls")
	fmt.Println("   • Reports are saved to ~/.ai-intel/")
	fmt.Println("   • Sync to Obsidian with: ai-intel sync-to-obsidian --mock")
	
	return nil
}

func printEmbeddedSources() {
	sources := getEmbeddedSources()
	
	priorityCounts := map[string]int{
		"critical": 0,
		"high":     0,
		"medium":   0,
	}
	
	for _, account := range sources {
		priorityCounts[account.Priority]++
	}
	
	fmt.Printf("\n   Total Accounts: %d\n", len(sources))
	fmt.Printf("   Critical: %d | High: %d | Medium: %d\n", 
		priorityCounts["critical"], priorityCounts["high"], priorityCounts["medium"])
	fmt.Println()
	
	fmt.Println("   Top Accounts:")
	for i, account := range sources {
		if i >= 10 {
			fmt.Printf("   ... and %d more\n", len(sources)-10)
			break
		}
		fmt.Printf("   • @%-20s (%s) - %s\n", account.Handle, account.Priority, account.Name)
	}
}

func printSources(config SourcesConfig) {
	sources := config.Sources.Twitter
	
	fmt.Printf("\n   Total Accounts: %d\n", len(sources))
	fmt.Printf("   Max tweets/account: %d\n", config.Settings.MaxTweetsPerAccount)
	fmt.Println()
	
	for i, account := range sources {
		if i >= 10 {
			fmt.Printf("   ... and %d more\n", len(sources)-10)
			break
		}
		fmt.Printf("   • @%-20s (%s) - %s\n", account.Handle, account.Priority, account.Name)
	}
}

func getEmbeddedSources() []TwitterAccount {
	// Top 30 AI Twitter accounts embedded in the binary
	return []TwitterAccount{
		{Handle: "sama", Name: "Sam Altman", Priority: "critical", Categories: []string{"industry", "openai"}},
		{Handle: "ylecun", Name: "Yann LeCun", Priority: "critical", Categories: []string{"research", "meta"}},
		{Handle: "jeremyphoward", Name: "Jeremy Howard", Priority: "critical", Categories: []string{"education", "fastai"}},
		{Handle: "karpathy", Name: "Andrej Karpathy", Priority: "critical", Categories: []string{"research", "tesla"}},
		{Handle: "goodfellow_ian", Name: "Ian Goodfellow", Priority: "high", Categories: []string{"research", "gan"}},
		{Handle: "hardmaru", Name: "David Ha", Priority: "high", Categories: []string{"research", "generative"}},
		{Handle: " bindureddy", Name: "Bindu Reddy", Priority: "high", Categories: []string{"industry", "startup"}},
		{Handle: "emollick", Name: "Ethan Mollick", Priority: "high", Categories: []string{"education", "wharton"}},
		{Handle: "DrJimFan", Name: "Jim Fan", Priority: "high", Categories: []string{"research", "nvidia"}},
		{Handle: "fchollet", Name: "François Chollet", Priority: "high", Categories: []string{"research", "keras"}},
		{Handle: "clementdelangue", Name: "Clément Delangue", Priority: "high", Categories: []string{"industry", "huggingface"}},
		{Handle: "gdb", Name: "Greg Brockman", Priority: "high", Categories: []string{"industry", "openai"}},
		{Handle: "ilyasut", Name: "Ilya Sutskever", Priority: "high", Categories: []string{"research", "openai"}},
		{Handle: "demishassabis", Name: "Demis Hassabis", Priority: "high", Categories: []string{"research", "deepmind"}},
		{Handle: "peterdiamandis", Name: "Peter Diamandis", Priority: "medium", Categories: []string{"future", "singularity"}},
		{Handle: "naval", Name: "Naval Ravikant", Priority: "medium", Categories: []string{"philosophy", "angellist"}},
		{Handle: "paulg", Name: "Paul Graham", Priority: "medium", Categories: []string{"startup", "yc"}},
		{Handle: "elonmusk", Name: "Elon Musk", Priority: "medium", Categories: []string{"industry", "tesla", "xai"}},
		{Handle: "satyanadella", Name: "Satya Nadella", Priority: "medium", Categories: []string{"industry", "microsoft"}},
		{Handle: "sundarpichai", Name: "Sundar Pichai", Priority: "medium", Categories: []string{"industry", "google"}},
		{Handle: "timnitgebru", Name: "Timnit Gebru", Priority: "medium", Categories: []string{"ethics", "research"}},
		{Handle: "mmitchell_ai", Name: "Margaret Mitchell", Priority: "medium", Categories: []string{"ethics", "research"}},
		{Handle: "jackclarkSF", Name: "Jack Clark", Priority: "medium", Categories: []string{"policy", "anthropic"}},
		{Handle: "mer__edith", Name: "Meredith Whittaker", Priority: "medium", Categories: []string{"policy", "signal"}},
		{Handle: "kai_fu_lee", Name: "Kai-Fu Lee", Priority: "medium", Categories: []string{"industry", "china"}},
		{Handle: "andrewyng", Name: "Andrew Ng", Priority: "medium", Categories: []string{"education", "coursera"}},
		{Handle: "felix_reda", Name: "Felix Reda", Priority: "medium", Categories: []string{"policy", "copyright"}},
		{Handle: "mjelswa", Name: "Marietje Schaake", Priority: "medium", Categories: []string{"policy", "eu"}},
		{Handle: "reasoning_trainer", Name: "Reasoning Trainer", Priority: "medium", Categories: []string{"research", "reasoning"}},
		{Handle: "AiThalder", Name: "AI Thalder", Priority: "medium", Categories: []string{"news", "aggregator"}},
	}
}

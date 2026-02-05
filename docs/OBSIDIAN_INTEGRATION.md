# Obsidian Integration for AI Intelligence System

## Overview

This integration automatically syncs AI intelligence reports from your intelligence gathering system to an Obsidian vault, enabling powerful note-taking, linking, and knowledge management capabilities.

## Directory Structure

```
~/Library/Mobile Documents/iCloud~md~obsidian/Documents/My Great Ideas/
├── Daily/
│   ├── 2024-01-15-AI-Intel.md
│   ├── 2024-01-16-AI-Intel.md
│   └── ...
└── Weekly/
    ├── Weekly-Summary-2024-01-14-to-2024-01-20.md
    ├── Weekly-Summary-2024-01-21-to-2024-01-27.md
    └── ...
```

## Features

- **Daily Reports**: Automatically generated with:
  - Executive summary of key insights
  - Categorized detailed analysis
  - Links to original sources
  - Tags for easy filtering
  - Raw notes section

- **Weekly Summaries**: Sunday reports with:
  - Week-at-a-glance highlights
  - Trending topics analysis
  - Top insights aggregation
  - Category breakdowns
  - Notable sources tracking
  - Action items for next week

- **Obsidian-Native Features**:
  - Wiki-style links between daily and weekly reports
  - YAML frontmatter for metadata
  - Consistent tagging system
  - Graph view compatible

## CLI Usage

### Sync Today's Report

```bash
ai-intel sync-to-obsidian
```

### Sync a Specific Date

```bash
ai-intel sync-to-obsidian --date 2024-01-15
```

### Sync Weekly Summary

```bash
ai-intel sync-to-obsidian --weekly
```

### Force Overwrite

```bash
ai-intel sync-to-obsidian --force
```

## Integration Architecture

```
┌─────────────────┐     ┌──────────────────┐     ┌─────────────────┐
│  Data Sources   │────▶│  Intelligence    │────▶│  Obsidian       │
│  - Twitter      │     │  Aggregator      │     │  Writer         │
│  - Reddit       │     │                  │     │                 │
│  - News APIs    │     │  (Go Service)    │     │  - Templates    │
│  - RSS Feeds    │     │                  │     │  - File I/O     │
└─────────────────┘     └──────────────────┘     └─────────────────┘
                                                        │
                                                        ▼
                                              ┌─────────────────┐
                                              │  Obsidian Vault │
                                              │  (iCloud Sync)  │
                                              └─────────────────┘
```

## Template System

### Daily Template Variables

| Variable | Type | Description |
|----------|------|-------------|
| `{{.Date}}` | string | Report date (YYYY-MM-DD) |
| `{{.GeneratedAt}}` | string | Generation timestamp |
| `{{.SourceCount}}` | int | Number of sources analyzed |
| `{{.KeyInsights}}` | []KeyInsight | Top 3-5 insights |
| `{{.Categories}}` | []Category | Grouped analysis |
| `{{.KeyLinks}}` | []Link | Important URLs |
| `{{.Tags}}` | []string | Search tags |
| `{{.RawNotes}}` | string | Additional notes |

### Weekly Template Variables

| Variable | Type | Description |
|----------|------|-------------|
| `{{.WeekStart}}` | string | Sunday date |
| `{{.WeekEnd}}` | string | Saturday date |
| `{{.WeeklyHighlights}}` | []DailyHighlight | Day-by-day themes |
| `{{.TrendingTopics}}` | []TrendingTopic | Most discussed topics |
| `{{.TopInsights}}` | []TopInsight | Best 5 insights |
| `{{.CategorySummaries}}` | []CategorySummary | Category aggregations |
| `{{.ActionItems}}` | []ActionItem | TODOs for next week |
| `{{.DailyReportLinks}}` | []DailyReportLink | Backlinks to dailies |

## Configuration

### Environment Variables

```bash
# Vault location (optional, uses default if not set)
export OBSIDIAN_VAULT_PATH="~/Library/Mobile Documents/iCloud~md~obsidian/Documents/My Great Ideas"

# Template directory
export AI_INTEL_TEMPLATE_DIR="./templates"

# API keys for data sources
export TWITTER_BEARER_TOKEN="..."
export REDDIT_CLIENT_ID="..."
export REDDIT_CLIENT_SECRET="..."
```

### Obsidian Settings Recommendations

1. **Daily Notes Plugin**: Enable and point to `Daily/` folder
2. **Tags**: Use `#ai-intel` for filtering
3. **Graph View**: Color nodes by folder (Daily=blue, Weekly=green)
4. **Templates**: Create templates in Obsidian for manual additions

## Extending the System

### Adding New Categories

Edit `templates/daily-intel.md.tpl`:

```markdown
### {{.NewCategoryName}}

{{range .NewCategoryItems}}
...
{{end}}
```

### Custom Data Sources

Implement the `intelligence.Source` interface:

```go
type Source interface {
    Fetch(ctx context.Context, date time.Time) ([]Insight, error)
    Name() string
}
```

### Custom Output Formats

Add new templates and extend `obsidian/writer.go`:

```go
func (w *ObsidianWriter) WriteCustomReport(data interface{}, templateName string) error {
    // Implementation
}
```

## Automation Ideas

### Cron Job (Daily at 9 PM)

```bash
0 21 * * * /usr/local/bin/ai-intel sync-to-obsidian >> /var/log/ai-intel.log 2>&1
```

### Sunday Weekly Summary

```bash
0 22 * * 0 /usr/local/bin/ai-intel sync-to-obsidian --weekly >> /var/log/ai-intel-weekly.log 2>&1
```

### macOS Shortcut

Create a Shortcut that:
1. Runs `ai-intel sync-to-obsidian`
2. Opens Obsidian to today's note
3. Shows notification on completion

## Troubleshooting

### Common Issues

| Issue | Solution |
|-------|----------|
| "Vault not found" | Check iCloud sync status |
| "Permission denied" | Ensure write access to vault folder |
| "Template not found" | Verify `templates/` directory path |
| Empty reports | Check API credentials and rate limits |

### Debug Mode

```bash
ai-intel sync-to-obsidian --date 2024-01-15 --verbose
```

## Future Enhancements

- [ ] Graph visualization of insight relationships
- [ ] Semantic search across all reports
- [ ] Integration with Obsidian Dataview plugin
- [ ] Mobile app notifications for important insights
- [ ] Automatic tagging based on content analysis
- [ ] Export to PDF for sharing

---

*Last updated: 2024-01-15*

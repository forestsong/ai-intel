# ai-intel

A CLI tool that aggregates AI intelligence from Twitter/X top accounts.

## Quick Start

```bash
# Build
go build -o ai-intel ./cmd/ai-intel

# Create config directory and file
mkdir -p ~/.ai-intel
cat > ~/.ai-intel/config.yaml << 'EOF'
accounts:
  - elonmusk
  - OpenAI
  - karpathy
  - jackclarkSF
openai:
  api_key: your-openai-api-key
  model: gpt-4o-mini
EOF

# Run
./ai-intel today
```

## Commands

- `ai-intel today` - Fetch and summarize today's AI tweets

## Output

Saved to `~/.ai-intel/daily/YYYY-MM-DD.md` as bilingual (English + Chinese) markdown.

## Architecture

```
cmd/ai-intel/
├── main.go        # CLI entry point
├── today.go       # Main command logic
├── fetch.go       # Tweet fetching (mock → bird CLI)
├── summarize.go   # AI summarization (mock → OpenAI API)
├── output.go      # File output handling
└── main_test.go   # Tests
```

## TODO

- [ ] Integrate bird CLI for real tweet fetching
- [ ] Integrate OpenAI API for real summarization
- [ ] Add date range commands (`yesterday`, `week`)
- [ ] Add filtering options
- [ ] Add output templates

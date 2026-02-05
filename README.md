# 🤖 AI Intel

> **Curated AI Intelligence from Twitter/X Top Accounts**
> 
> *Built with [Peter Steinberger's](https://twitter.com/steipete) agentic engineering philosophy*

---

## 🦞 World's First Project Built by Peter's Digital Twin

> **This is the world's first project built using Peter Steinberger's digital twin - an AI agent embodying his philosophy, methodology, and engineering principles.**
> 
> Every line of code was written through collaborative dialogue with "Peter" (an AI agent trained on his writings, interviews, and open-source work), following his iconic principles:
> - **"I ship code I don't read"** - Focus on architecture, let AI handle implementation
> - **No plan mode** - Iterate through conversation, not upfront specs  
> - **Close the loop** - Agents verify their own work
> - **Start with CLI** - Build the minimal viable product first

**Built in ~3 hours by a single human + Peter's digital twin running 4 parallel agents.**

---

[![Go Version](https://img.shields.io/badge/go-%3E%3D1.21-blue)](https://golang.org/)
[![License](https://img.shields.io/badge/license-MIT-green)](LICENSE)

---

## 🦞 What is this?

**AI Intel** is a CLI tool that automatically aggregates and summarizes AI-related content from curated Twitter/X accounts, delivering bilingual (English + Chinese) intelligence reports to your local storage or Obsidian vault.

This project was built following **Peter Steinberger's** agentic engineering philosophy:
- **"I ship code I don't read"** - AI writes the code, focus on architecture
- **No plan mode** - Iterate through dialogue, not upfront specs
- **Close the loop** - Agents verify their own work
- **Start with CLI** - Build CLI first, then extend

---

## ✨ Features

- 🔍 **Curated Sources** - 30+ top AI Twitter accounts (OpenAI, Anthropic, DeepMind, researchers, etc.)
- 🌐 **Bilingual Output** - English tweets with Chinese summaries
- 📊 **Multiple Modes**:
  - `today` - Generate daily AI intelligence report
  - `today-api` - Fetch real tweets via TwitterAPI.io
  - `week` - Weekly summary aggregation
  - `sync-to-obsidian` - Auto-sync to Obsidian vault
- 📝 **Markdown Reports** - Clean, structured output with links and tags
- ⚡ **Fast & Lightweight** - Built in Go, single binary

---

## 🚀 Quick Start

### Installation

```bash
# Clone the repository
git clone https://github.com/forestsong/ai-intel.git
cd ai-intel/cmd/ai-intel

# Build the binary
go build -o ai-intel .

# Or install directly
go install ./cmd/ai-intel
```

### Configuration

1. **Get TwitterAPI.io API Key** (free tier available):
   ```bash
   # Visit https://twitterapi.io and sign up
   # Copy your API key
   ```

2. **Set environment variable**:
   ```bash
   export TWITTERAPI_KEY="your-api-key-here"
   ```

### Usage

```bash
# Generate today's AI intelligence report (real data)
ai-intel today-api

# Generate mock report (for testing)
ai-intel today --mock

# Generate weekly summary
ai-intel week --mock

# Sync to Obsidian vault
ai-intel sync-to-obsidian

# Show configuration
ai-intel config
```

### Output

Reports are saved to:
- **Daily**: `~/.ai-intel/daily/YYYY-MM-DD-AI-Intel-API.md`
- **Obsidian**: `~/Library/Mobile Documents/iCloud~md~obsidian/Documents/My Great Ideas/Daily/`

---

## 🦞 The Peter Steinberger Methodology

This project embodies the core principles of **agentic engineering** as practiced by Peter Steinberger:

### 1. **Vibe Coding is the Way**
> "I ship code I don't read. AI writes the code, I focus on architecture and taste."

- AI agents wrote ~90% of this codebase
- Human oversight on architecture and design decisions
- 6,600+ commits/month level productivity for solo builders

### 2. **No Plan Mode**
> "Plan mode was a hack for older models. I just write 'let's discuss' and have a conversation."

- No upfront spec documents
- Iterative development through dialogue
- Let AI explore unexpected directions

### 3. **Close the Loop**
> "Agents must verify their own work. Compile, lint, execute, validate."

- Build and test in the same context
- Local CI beats remote CI
- Automated verification at every step

### 4. **Start with CLI**
> "Whatever you build, start with the model and a CLI first."

- CLI as the primary interface
- Agents can call it directly
- Extensible foundation for future features

### 5. **Blast Radius Control**
> "Small changes = many small bombs. Big changes = one Fat Man."

- Parallel development on small features
- Isolated big refactors
- Always know the scope of changes

---

## 📊 Monitored Accounts

The tool tracks 30+ curated AI accounts across categories:

| Category | Accounts |
|----------|----------|
| **AI Labs** | OpenAI, AnthropicAI, GoogleDeepMind, GeminiApp, MistralAI, AIatMeta, xAI |
| **Researchers** | karpathy, ylecun, emollick, _jasonwei, hardmaru, jeremyphoward |
| **Engineers** | simonw, steipete, sama, gdb, sharifshameem, amasad |
| **Investors** | paulg, eladgil, VinodKhosla |
| **Products** | mustafasuleyman, demishassabis, satyanadella |

See full list in [`config/sources.yaml`](config/sources.yaml)

---

## 🏗️ Architecture

```
┌─────────────────────────────────────────────────────────────┐
│  Data Sources (TwitterAPI.io)                                │
│  ├── @karpathy, @simonw, @sama, @OpenAI...                  │
└──────────────────────┬──────────────────────────────────────┘
                       │
                       ▼
┌─────────────────────────────────────────────────────────────┐
│  AI Intel CLI (Go)                                           │
│  ├── cmd/ai-intel/      # CLI commands                      │
│  ├── intelligence/      # Data fetching                     │
│  ├── obsidian/          # Obsidian integration              │
│  └── templates/         # Report templates                  │
└──────────────────────┬──────────────────────────────────────┘
                       │
                       ▼
┌─────────────────────────────────────────────────────────────┐
│  Output                                                      │
│  ├── ~/.ai-intel/daily/        # Local reports              │
│  └── Obsidian Vault (optional) # Knowledge management       │
└─────────────────────────────────────────────────────────────┘
```

---

## 🛠️ Development

### Tech Stack

- **Language**: Go 1.21+
- **CLI Framework**: [Cobra](https://github.com/spf13/cobra)
- **API**: [TwitterAPI.io](https://twitterapi.io) (Twitter/X data)
- **Templates**: Go `text/template`
- **Storage**: Local filesystem + Obsidian

### Project Structure

```
ai-intel/
├── cmd/ai-intel/         # CLI application
│   ├── main.go          # Entry point
│   ├── today.go         # Daily report (mock)
│   ├── today_api.go     # Daily report (real data)
│   ├── today_real.go    # Bird CLI integration
│   ├── week.go          # Weekly summary
│   ├── sync.go          # Obsidian sync
│   ├── config.go        # Configuration
│   ├── fetch_api.go     # TwitterAPI.io client
│   └── fetch_bird.go    # Bird CLI client
├── intelligence/        # Data models and fetchers
├── obsidian/           # Obsidian integration
├── templates/          # Markdown templates
├── config/             # Account configurations
└── docs/              # Documentation
```

### Building

```bash
# Build for current platform
go build -o ai-intel ./cmd/ai-intel

# Build for all platforms
GOOS=darwin GOARCH=amd64 go build -o ai-intel-darwin ./cmd/ai-intel
GOOS=linux GOARCH=amd64 go build -o ai-intel-linux ./cmd/ai-intel
GOOS=windows GOARCH=amd64 go build -o ai-intel.exe ./cmd/ai-intel
```

---

## 📝 Example Output

### Daily Report Structure

```markdown
# AI Intelligence Report - 2026-02-05 (Live Data)

**Generated:** 2026-02-05 22:44:30  
**Source:** TwitterAPI.io  
**Tweets:** 160 from 8 accounts  

## English

### Latest AI Tweets

**@karpathy**: A lot of people quote tweeted this as 1 year anniversary of vibe coding...

[View on X](https://x.com/karpathy/status/...)

**@simonw**: The CIA just stopped publishing their World Factbook...

[View on X](https://x.com/simonw/status/...)

---

## 中文摘要

*使用 AI 翻译生成中...*

共抓取 160 条推文，来自 8 个 AI 领域账号。

---
*Generated by ai-intel | TwitterAPI.io | 2026-02-05*
```

---

## 🙏 Credits

This project was built using **Peter Steinberger's** agentic engineering methodology:

- **Philosophy**: [Peter's Blog](https://steipete.me)
- **Tooling**: [OpenClaw](https://openclaw.ai) - Personal AI assistant framework
- **Community**: [Claude Code Anonymous](https://twitter.com/hashtag/ClaudeCodeAnonymous)

> "Ship beats perfect. Build tools to solve your own problems, then share them." - Peter Steinberger

---

## 📄 License

MIT License - feel free to use, modify, and share!

---

## 🤝 Contributing

This is a personal project built with AI agents. Contributions welcome!

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add some amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

---

## 🔮 Future Roadmap

- [ ] AI-powered Chinese translation
- [ ] Smart categorization and tagging
- [ ] Weekly trend analysis
- [ ] More data sources (Reddit, HN, etc.)
- [ ] Web dashboard
- [ ] RSS feed output

---

Built with ⚡ by [forestsong](https://github.com/forestsong) using AI agents and Peter Steinberger's methodology.

🦞 *The future of software development is agentic.*

# Fetching Twitter/X Content: A Practical Guide (2025)

## Executive Summary

Twitter/X has made data access significantly harder since 2023. Here's what **actually works TODAY** for fetching tweets from specific accounts, ranked by practicality:

| Method | Cost | Setup | Reliability | Best For |
|--------|------|-------|-------------|----------|
| **bird CLI** | Free | 5 min | ★★★☆☆ | Personal use, scripts |
| **twitterapi.io** | $0.15/1k tweets | 5 min | ★★★★☆ | Production apps |
| **Apify** | $0.45/1k tweets | 30 min | ★★★★☆ | Data pipelines |
| **Twitter API v2** | $100-5000/mo | 1-2 days | ★★★★★ | Enterprise only |
| **DIY Scraping** | $10-50/day | Weeks | ★★☆☆☆ | Not recommended |
| **Nitter** | Server costs | Days | ★☆☆☆☆ | Dead in 2025 |

---

## Recommended Approach: bird CLI

**bird** by Peter Steinberger is the most practical solution for personal/development use in 2025.

### What is bird?

- A fast CLI for Twitter/X that uses **cookie authentication** (your existing browser session)
- Fetches tweets via X's internal GraphQL endpoints
- Supports reading tweets, bookmarks, lists, followers, and more
- **WARNING**: X can change endpoints at any time - expect occasional breakage

### Installation

```bash
# npm
npm install -g @steipete/bird

# Homebrew (macOS)
brew install steipete/tap/bird

# One-shot (no install)
bunx @steipete/bird whoami
```

### Authentication

bird extracts cookies from your browser automatically:

```bash
# Check which credentials are available
bird check

# Show which account you're logged in as
bird whoami
```

Supported browsers (in order of preference):
- Safari (macOS)
- Chrome
- Firefox

Or set cookies manually:
```bash
export AUTH_TOKEN="your_auth_token"
export CT0="your_ct0_token"
```

### Fetching Tweets from Specific Accounts

```bash
# Fetch recent tweets from a user
bird user-tweets @karpathy -n 20

# Get JSON output for parsing
bird user-tweets @karpathy -n 20 --json

# Fetch all available tweets (paginated)
bird user-tweets @karpathy --all --json

# Read a specific tweet
bird read https://x.com/karpathy/status/1234567890

# Search for tweets from specific accounts
bird search "from:karpathy OR from:simonw" -n 50

# Get mentions of a user
bird mentions --user @karpathy -n 20
```

### Batch Fetching from Multiple Accounts

Create a script to fetch from all accounts in your YAML config:

```bash
#!/bin/bash
# fetch-ai-tweets.sh

ACCOUNTS=("karpathy" "simonw" "paulg" "sama" "ylecun")
OUTPUT_DIR="./tweets"
mkdir -p $OUTPUT_DIR

for account in "${ACCOUNTS[@]}"; do
    echo "Fetching tweets from @$account..."
    bird user-tweets @$account -n 20 --json > "$OUTPUT_DIR/$account-$(date +%Y%m%d).json"
    sleep 2  # Be nice to the API
done
```

### Limitations of bird

1. **Requires active Twitter/X account** - You need to have a valid session
2. **Rate limited** - X can throttle or block requests
3. **Can break** - X changes their GraphQL query IDs frequently
4. **Not for tweeting** - bird warns against using it to post tweets (you'll get blocked)
5. **Session expiry** - Cookies expire; you'll need to re-authenticate periodically

### Refreshing Query IDs

If bird stops working, X probably rotated their GraphQL query IDs:

```bash
# Refresh the query ID cache
bird query-ids --fresh
```

---

## Alternative: twitterapi.io

For production applications or higher volume needs.

### Pros
- 100,000 free credits on signup (~6,600 tweets)
- $0.15 per 1,000 tweets after that
- Credits never expire
- 142+ requests/sec throughput
- Webhook support
- OpenAPI spec available

### Cons
- No recurring free tier after signup bonus
- Third-party dependency

### Example Usage

```bash
# Get user tweets
curl -H "x-api-key: YOUR_API_KEY" \
  "https://api.twitterapi.io/v1/user_tweets?user_id=karpathy"
```

```javascript
// Node.js example
const response = await fetch(
  `https://api.twitterapi.io/v1/user_tweets?user_id=${userId}`,
  { headers: { 'x-api-key': process.env.TWITTERAPI_KEY } }
);
const tweets = await response.json();
```

---

## Alternative: Twitter API v2 (Enterprise Only)

**Status: Prohibitively expensive for most use cases**

Twitter/X killed their free tier in 2023. Current pricing:

- **Basic**: $100/month (limited endpoints)
- **Pro**: $5,000/month
- **Enterprise**: Custom pricing (reportedly $42,000-500,000/year)

Unless you're a large enterprise, this is not viable.

---

## What Doesn't Work in 2025

### Nitter (RIP)
- Public instances get blocked within hours
- Self-hosting requires guest account pools and proxies (~40% failure rate)
- Original project essentially abandoned

### DIY Scraping
- Requires residential proxies ($10-50/day)
- High maintenance (15+ hrs/week)
- Your personal account will likely get banned
- Fingerprinting detection is very sophisticated

### RSS Feeds
- Twitter killed RSS support years ago
- Third-party RSS bridges rely on the same fragile scraping techniques

---

## Recommended Architecture

For a robust AI news aggregation system:

```
┌─────────────────┐
│  YAML Config    │
│  (accounts list)│
└────────┬────────┘
         │
         ▼
┌─────────────────┐
│  Scheduled Job  │
│  (cron/systemd) │
└────────┬────────┘
         │
         ▼
┌─────────────────┐     ┌─────────────────┐
│   bird CLI      │────▶│  JSON/Database  │
│  (fetch tweets) │     │  (store tweets) │
└─────────────────┘     └─────────────────┘
                                 │
                                 ▼
                        ┌─────────────────┐
                        │  Filter/Dedupe  │
                        │  (LLM summary)  │
                        └─────────────────┘
```

### Sample Implementation

```python
#!/usr/bin/env python3
"""Fetch tweets from AI accounts using bird CLI"""

import subprocess
import json
import yaml
from datetime import datetime
from pathlib import Path

def fetch_account_tweets(handle: str, count: int = 20) -> list:
    """Fetch tweets for a single account using bird CLI"""
    try:
        result = subprocess.run(
            ["bird", "user-tweets", f"@{handle}", "-n", str(count), "--json"],
            capture_output=True,
            text=True,
            timeout=30
        )
        data = json.loads(result.stdout)
        return data.get("tweets", [])
    except Exception as e:
        print(f"Error fetching @{handle}: {e}")
        return []

def load_accounts(config_path: str) -> list:
    """Load high-priority accounts from YAML config"""
    with open(config_path) as f:
        config = yaml.safe_load(f)
    
    accounts = []
    for category in config["accounts"].values():
        for acc in category["accounts"]:
            if acc.get("priority") == "high":
                accounts.append(acc["handle"])
    return accounts

def main():
    config_path = "ai-twitter-accounts.yaml"
    accounts = load_accounts(config_path)
    
    all_tweets = []
    for handle in accounts:
        print(f"Fetching @{handle}...")
        tweets = fetch_account_tweets(handle)
        for t in tweets:
            t["_fetched_from"] = handle
            t["_fetched_at"] = datetime.now().isoformat()
        all_tweets.extend(tweets)
    
    # Save to file
    output_dir = Path("tweets")
    output_dir.mkdir(exist_ok=True)
    
    output_file = output_dir / f"tweets-{datetime.now():%Y%m%d-%H%M%S}.json"
    with open(output_file, "w") as f:
        json.dump(all_tweets, f, indent=2)
    
    print(f"Saved {len(all_tweets)} tweets to {output_file}")

if __name__ == "__main__":
    main()
```

---

## Rate Limiting & Best Practices

### bird CLI Limits
- Don't fetch more than every 15 minutes per account
- Add delays between requests (2-5 seconds)
- Use `--max-pages` instead of `--all` for large accounts
- Cache results to avoid re-fetching

### Respecting Twitter/X
- Only fetch what you need
- Don't automate likes/retweets/follows
- Consider using Lists on X and `bird list-timeline` instead

### Handling Failures
```bash
# Retry logic with backoff
for i in 1 2 3; do
    bird user-tweets @karpathy -n 20 --json && break
    echo "Attempt $i failed, retrying..."
    sleep $((i * 5))
done
```

---

## Summary

| Use Case | Recommended Tool |
|----------|-----------------|
| Personal news consumption | bird CLI + cron |
| Small project/prototype | bird CLI |
| Production app | twitterapi.io |
| Enterprise/High volume | Twitter API v2 (if budget allows) |
| Research/Academic | bird CLI + rate limiting |

**Bottom line**: Start with bird CLI. If you hit limits or need production reliability, migrate to twitterapi.io.

---

## Resources

- **bird CLI**: https://github.com/steipete/bird
- **twitterapi.io**: https://twitterapi.io
- **Twitter API v2**: https://developer.twitter.com/en/docs/twitter-api
- **This project's account list**: `ai-twitter-accounts.yaml`

## File: `README.md` (Short & Clear)

```markdown
# YouTube Comment Bot

Automate YouTube comment posting with multiple accounts. Post comments via command-line or Telegram bot with support for 2-level conversations and @mentions.

---

## 🚀 Quick Setup

### 1. Prerequisites

- Go 1.21+
- Google Cloud Project with YouTube Data API v3 enabled
- OAuth 2.0 credentials (download as `credentials.json`)

### 2. Install

```bash
git clone https://github.com/yourusername/youtube_project.git
cd youtube_project
go mod download
```

### 3. Configure

Create `config.json`:

```json
{
  "accounts": [
    {
      "email": "account1@gmail.com",
      "token_file": "token_account1@gmail.com.json"
    },
    {
      "email": "account2@gmail.com",
      "token_file": "token_account2@gmail.com.json"
    }
  ],
  "delay_between_comments_seconds": 60,
  "credentials_file": "credentials.json",
  "conversation_file": "conversation.json",
  "tokens_directory": "tokens"
}
```

### 4. Authenticate

```bash
go run cmd/auth/main.go account1@gmail.com
go run cmd/auth/main.go account2@gmail.com
```

---

## 💬 Usage

### Option A: Command-Line

Create `conversation.json`:

```json
{
  "comments": [
    {
      "id": "c1",
      "parent": null,
      "account": "account1@gmail.com",
      "text": "Great video!",
      "mention": null
    },
    {
      "id": "c1_r1",
      "parent": "c1",
      "account": "account2@gmail.com",
      "text": "I agree!",
      "mention": "account1@gmail.com"
    }
  ]
}
```

Post comments:

```bash
go run cmd/poster/main.go VIDEO_ID
go run cmd/poster/main.go -conversation custom.json VIDEO_ID
```

### Option B: Telegram Bot

Start bot:

```bash
export TELEGRAM_BOT_TOKEN="your_token"
go run cmd/bot/main.go
```

Usage:
1. Send JSON to bot
2. Send video ID
3. Watch live progress

---

## 📁 Project Structure

```
youtube_project/
├── cmd/
│   ├── auth/main.go           # Authenticate accounts
│   ├── poster/main.go         # Post comments via CLI
│   └── bot/main.go            # Telegram bot
├── internal/
│   ├── config/                # Config parser
│   ├── conversation/          # JSON parser
│   ├── youtube/               # YouTube API
│   └── telegram/              # Bot logic
├── config.json                # Your configuration
├── platform_config.json       # Your platform configuration
├── conversation.json          # Comments (for CLI)
├── credentials.json           # Google OAuth
└── tokens/                    # Auth tokens (auto-generated)
```

---

## 🔐 Security

Never commit these files:

```
credentials.json
config.json
tokens/
bot_conversations/
```

If accidentally committed, remove from Git history:

```bash
git filter-repo --invert-paths --path credentials.json --path tokens/ --force
git push origin --force --all
```

Then revoke old tokens in Google Cloud Console and re-authenticate.

---

## 📝 License

Educational purposes only. Use responsibly and comply with YouTube's Terms of Service.

---

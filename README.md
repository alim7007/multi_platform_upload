## YouTube Comment Bot - Simple 2-Level Edition

Auto-post YouTube comments with multiple accounts. Supports top-level comments and replies with @mentions (YouTube's 2-level limit).

---

## 🚀 Quick Setup

### 1. Google Cloud Setup
1. Create project at [Google Cloud Console](https://console.cloud.google.com/)
2. Enable **YouTube Data API v3**
3. Create **OAuth 2.0 Desktop App** credentials
4. Download as `credentials.json`
5. Add test users (your Gmail accounts)

### 2. Install & Configure

```bash
# Initialize project
go mod init github.com/alim7007/youtube_project
go get google.golang.org/api/youtube/v3
go get golang.org/x/oauth2/google

# Create config.json
{
  "accounts": [
    {
      "email": "account1@gmail.com",
      "token_file": "token_account1@gmail.com.json"
    }
  ],
  "delay_between_comments_seconds": 30,
  "credentials_file": "credentials.json",
  "conversation_file": "conversation.json",
  "tokens_directory": "tokens"
}
```

### 3. Authenticate Accounts

```bash
go run cmd/auth/main.go account1@gmail.com
```

---

## 💬 Conversation Format

**Simple 2-level structure:**

```json
{
  "comments": [
    {
      "id": "c1",
      "parent": null,
      "account": "account1@gmail.com",
      "text": "Top-level comment",
      "mention": null
    },
    {
      "id": "r1",
      "parent": "c1",
      "account": "account2@gmail.com",
      "text": "First reply",
      "mention": null
    },
    {
      "id": "r2",
      "parent": "c1",
      "account": "account3@gmail.com",
      "text": "Replying to first person",
      "mention": "account2@gmail.com"
    }
  ]
}
```

**Fields:**
- `id` - Unique name (can be anything: c1, r1, comment_5, etc.)
- `parent` - `null` for top-level, or ID of top-level comment for replies
- `account` - Email of poster
- `text` - Comment text
- `mention` - Email to @mention (fetches real YouTube username)

**Result on YouTube:**
```
😊 account1: Top-level comment
  ↳ 😊 account2: First reply
  ↳ 😊 account3: @account2_username Replying to first person
```

---

## 🎯 Usage

```bash
# Post comments
go run cmd/poster/main.go VIDEO_ID

# Example
go run cmd/poster/main.go dQw4w9WgXcQ
```

**Get video ID:**
- `youtube.com/watch?v=dQw4w9WgXcQ` → `dQw4w9WgXcQ`
- `youtu.be/dQw4w9WgXcQ` → `dQw4w9WgXcQ`

---

## 🛠️ Project Structure

```
youtube_project/
├── cmd/
│   ├── auth/main.go       - Authenticate accounts
│   └── poster/main.go     - Post comments
├── internal/
│   ├── browser/           - Open browser for OAuth
│   ├── config/            - Load config.json
│   ├── conversation/      - Parse conversation.json
│   └── youtube/           - YouTube API calls
├── tokens/                - OAuth tokens (auto-generated)
├── config.json            - Settings
├── conversation.json      - Your comments
└── credentials.json       - Google OAuth credentials
```

---

## ⚙️ Configuration Tips

**Delays:**
- Testing: 10-20 seconds
- Production: 30-60 seconds (more natural)

**Limits:**
- YouTube API: 10,000 units/day default
- Each comment: 50 units
- Max ~200 comments/day

---

## 🐛 Common Issues

| Error | Fix |
|-------|-----|
| `403: forbidden` | Verify phone on YouTube channel |
| `parent must be top-level` | All replies must point to top-level comments only |
| `quotaExceeded` | Hit daily API limit, wait 24h |
| `Failed to get channel info` | Re-authenticate: `go run cmd/auth/main.go EMAIL` |

---

## 🔒 Security

Add to `.gitignore`:
```
credentials.json
tokens/
*.token.json
```

---

## 📋 Example Workflow

```bash
# 1. Authenticate
go run cmd/auth/main.go user1@gmail.com
go run cmd/auth/main.go user2@gmail.com

# 2. Edit conversation.json (add your comments)

# 3. Post to video
go run cmd/poster/main.go dQw4w9WgXcQ

# Output:
# 🎬 Video ID: dQw4w9WgXcQ
# ✅ user1@gmail.com (Channel: John's Channel)
#    Username: @johnschannel
# [1/3] 💬 user1@gmail.com (c1)
#      "Amazing video!"
#      ✅ Posted as top-level
# [2/3]   ↳ 💬 user2@gmail.com (r1)
#        [Mentioning: @johnschannel]
#        "I agree!"
#        ✅ Posted as reply
```

###########################################################################
###########################################################################
###########################################################################
###########################################################################

## 🤖 Telegram Bot Usage

### Setup

1. **Create Telegram Bot:**
   - Talk to [@BotFather](https://t.me/BotFather) on Telegram
   - Send `/newbot` and follow instructions
   - Save your bot token

2. **Set Environment Variable:**
```bash
   export TELEGRAM_BOT_TOKEN="your_bot_token_here"

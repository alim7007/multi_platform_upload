# YouTube Comment Bot - Professional Edition

A sophisticated Go application for automating YouTube comment threads with multiple accounts, supporting nested replies and complex conversation structures.

## 🌟 Features

- ✅ **Multi-account support** - Use multiple YouTube accounts
- ✅ **Nested replies** - Support for multi-level comment threads
- ✅ **Flexible conversation structure** - JSON-based comment definitions
- ✅ **Visual feedback** - Progress indicators and tree visualization
- ✅ **Error handling** - Robust error recovery and reporting
- ✅ **Configurable delays** - Natural posting patterns

## 📁 Project Structure

```
youtube_project/
├── cmd/                          ← Executable programs
│   ├── auth/main.go              ← Run to authenticate accounts
│   └── poster/main.go            ← Run to post comments
├── internal/                     ← Core logic (reusable code)
│   ├── browser/browser.go        ← Opens browser
│   ├── config/config.go          ← Loads config.json
│   ├── conversation/parser.go    ← Parses comments & builds tree
│   └── youtube/
│       ├── client.go             ← Creates YouTube API connection
│       └── comment.go            ← Posts comments to YouTube
├── tools/                        ← Helper utilities
│   ├── convert/main.go           ← Converts old format
│   └── visualize/main.go         ← Shows comment tree
├── tokens/                       ← OAuth tokens (auto-generated)
├── config.json                   ← Your settings
├── conversation.json             ← Your comments
└── credentials.json              ← Google API credentials
```

## 🚀 Quick Start

### Prerequisites

- Go 1.21 or higher
- YouTube channel(s)
- Google Cloud Project with YouTube Data API v3 enabled

### 1. Setup Google Cloud Project

1. Go to [Google Cloud Console](https://console.cloud.google.com/)
2. Create a new project (or select existing)
3. Enable **YouTube Data API v3**:
   - Go to "APIs & Services" → "Library"
   - Search for "YouTube Data API v3"
   - Click and enable it

### 2. Create OAuth Credentials

1. Go to "APIs & Services" → "Credentials"
2. Click "Create Credentials" → "OAuth client ID"
3. If prompted, configure OAuth consent screen:
   - Choose "External" user type
   - Fill in app name and support email
   - Add your test user emails (all accounts you'll use)
   - Save and continue
4. For Application type, choose "Desktop app"
5. Name it (e.g., "YouTube Comment Bot")
6. Download the credentials JSON
7. Save it as `credentials.json` in your project root

### 3. Clone and Initialize Project

```bash
# Create project directory
mkdir youtube_project
cd youtube_project

# Initialize Go module
go mod init github.com/alim7007/youtube_project

# Install dependencies
go get google.golang.org/api/youtube/v3
go get golang.org/x/oauth2/google
go get golang.org/x/oauth2

# Create directory structure
mkdir -p cmd/auth cmd/poster internal/{config,youtube,conversation,browser} tokens tools
```

### 4. Configure Accounts

Create `config.json`:

```json
{
  "accounts": [
    {
      "email": "your-account1@gmail.com",
      "token_file": "token_your-account1@gmail.com.json"
    },
    {
      "email": "your-account2@gmail.com",
      "token_file": "token_your-account2@gmail.com.json"
    }
  ],
  "delay_between_comments_seconds": 60,
  "credentials_file": "credentials.json",
  "conversation_file": "conversation.json",
  "tokens_directory": "tokens"
}
```

### 5. Authenticate Accounts

Run for each account in your config:

```bash
go run cmd/auth/main.go your-account1@gmail.com
go run cmd/auth/main.go your-account2@gmail.com
```

This will:
1. Open a browser for Google authentication
2. Ask you to grant permissions
3. Save the token in `tokens/` directory

**Important**: Make sure each email is added as a test user in Google Cloud Console.

## 💬 Conversation Format

The `conversation.json` file defines your comment structure:

```json
{
  "comments": [
    {
      "id": "comment_1",
      "parent": null,
      "account": "account1@gmail.com",
      "text": "This is a top-level comment"
    },
    {
      "id": "comment_1_reply_1",
      "parent": "comment_1",
      "account": "account2@gmail.com",
      "text": "This is a reply to comment_1"
    },
    {
      "id": "comment_1_reply_1_reply_1",
      "parent": "comment_1_reply_1",
      "account": "account1@gmail.com",
      "text": "This is a nested reply (3rd level)"
    },
    {
      "id": "comment_2",
      "parent": null,
      "account": "account2@gmail.com",
      "text": "Another top-level comment"
    }
  ]
}
```

### Field Reference

| Field | Type | Description |
|-------|------|-------------|
| `id` | string | Unique identifier for the comment |
| `parent` | string/null | ID of parent comment, `null` for top-level |
| `account` | string | Email of the posting account |
| `text` | string | The comment content |

### Nesting Rules

- Top-level comments have `"parent": null`
- Replies reference their parent's `id`
- You can nest replies to any depth
- Comments are posted in tree order (parents before children)

## 🎯 Usage

### Post Comments to a Video

```bash
go run cmd/poster/main.go VIDEO_ID
```

Example:
```bash
go run cmd/poster/main.go dQw4w9WgXcQ
```

### Get Video ID from URL

- `https://www.youtube.com/watch?v=VIDEO_ID` → Extract VIDEO_ID
- `https://youtube.com/shorts/VIDEO_ID` → Extract VIDEO_ID
- `https://youtu.be/VIDEO_ID` → Extract VIDEO_ID

## 🛠️ Utility Tools

### Visualize Conversation Structure

```bash
go run tools/visualize/main.go conversation.json
```

Output:
```
📊 CONVERSATION STRUCTURE VISUALIZATION
════════════════════════════════════════

📈 Statistics:
   • Total comments: 21
   • Top-level comments: 8
   • Replies: 13
   • Maximum depth: 3 levels

🌳 Comment Tree:

├── [comment_1] account1@...
    📝 "This is a top-level comment"
│
│   ├── [comment_1_reply_1] account2@...
│       📝 "This is a reply"
│   │
│   │   └── [comment_1_reply_1_reply_1] account1@...
│           📝 "Nested reply"
│
└── [comment_2] account2@...
    📝 "Another top-level comment"
```

### Convert Old Format

If you have conversations in the old format:

```bash
go run tools/convert/main.go old_conversation.json conversation.json
```

## 🎨 Output Example

```
🎬 Video ID: dQw4w9WgXcQ
────────────────────────────────────────

📊 Comment Statistics:
   • Total comments: 21
   • Top-level comments: 8
   • Maximum nesting depth: 3 levels
   • Delay between comments: 60 seconds

👥 Comments per account:
   • account1@gmail.com: 11 comments
   • account2@gmail.com: 10 comments

🚀 Starting to post comments...

[1/21] 💬 account1@gmail.com (comment_1)
       "This is a top-level comment"
       ✅ Posted as top-level comment (ID: UgxABC...)

⏳ Waiting 60 seconds before next comment...

[2/21]   ↳ 💬 account2@gmail.com (comment_1_reply_1)
         "This is a reply"
         ✅ Posted as reply to comment_1 (ID: UgxDEF...)
```

## ⚙️ Configuration Options

### Delay Settings

In `config.json`:
```json
"delay_between_comments_seconds": 60
```

Recommended values:
- Testing: 5-10 seconds
- Production: 30-120 seconds (looks more natural)

### Multiple Accounts

Add as many accounts as needed. Each requires:
1. Email address
2. Token file (generated via auth)
3. Must be test user in Google Cloud Console

## 🔒 Security Best Practices

1. **Never commit sensitive files**:
   ```gitignore
   credentials.json
   tokens/
   *.token.json
   ```

2. **Rotate tokens periodically**
3. **Use environment variables for production**
4. **Limit API quota usage**

## 🐛 Troubleshooting

### Common Issues

| Error | Solution |
|-------|----------|
| `403: forbidden` | Account needs channel verification or phone verification |
| `403: ineligibleAccount` | Old Google+ issue - try commenting manually first |
| `400: parentIdMissing` | Parent comment failed to post - check previous errors |
| `parent comment not found` | Check parent ID references in conversation.json |
| `quotaExceeded` | Hit API limits - wait or increase quota in Google Cloud |

### Debug Mode

For verbose output, modify the poster to include debug logs:

```go
// Add to cmd/poster/main.go
if os.Getenv("DEBUG") == "true" {
    // Add debug output
}
```

Run with:
```bash
DEBUG=true go run cmd/poster/main.go VIDEO_ID
```

## 📊 API Quotas

YouTube Data API v3 quotas:
- Default: 10,000 units/day
- Comment insert: 50 units
- Comment thread insert: 50 units

Calculate your usage:
- Top-level comment: 50 units
- Reply: 50 units
- Maximum comments/day: ~200 (with default quota)

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch
3. Commit your changes
4. Push to the branch
5. Create a Pull Request

## 📝 License

MIT License - Use at your own risk. Always respect YouTube's Terms of Service.

## ⚠️ Disclaimer

This tool is for educational purposes. Use responsibly and in accordance with YouTube's Terms of Service and Community Guidelines. The authors are not responsible for any misuse or violations.

## 🆘 Support

For issues or questions:
1. Check the troubleshooting section
2. Review closed issues on GitHub
3. Open a new issue with details:
   - Error message
   - Config file (without credentials)
   - Steps to reproduce
# YouTube Multi-Platform Automation Tool

Professional automation tool for YouTube comments and multi-platform video distribution, built with Clean Architecture principles in Go.

## 📖 Table of Contents

- [Features](#-features)
- [Prerequisites](#-prerequisites)
- [Installation](#️-installation)
- [Configuration](#️-configuration)
- [Authentication](#-authentication)
- [Usage Guide](#-usage-guide)
  - [Comment Posting (CLI)](#option-a-comment-poster-cli)
  - [Telegram Bot](#option-b-telegram-bot)
  - [Video Distribution](#option-c-video-distributor-cli)
- [Telegram Bot Features](#-telegram-bot-detailed-guide)
- [Project Structure](#️-project-structure)
- [Architecture](#-architecture)
- [Development](#-development)
- [Troubleshooting](#-troubleshooting)
- [Security](#-security)

---

## 🚀 Features

### Core Capabilities
- ✅ **Comment Automation**: Post structured conversations to YouTube videos with multiple accounts
- ✅ **Telegram Bot Integration**: Interactive bot for comments and video uploads
- ✅ **Multi-Platform Distribution**: Upload videos to YouTube and TikTok
- ✅ **Multi-Account Support**: Manage and rotate multiple YouTube accounts
- ✅ **Real-Time Progress**: Live progress bars and status updates
- ✅ **Parallel Processing**: Multiple users can work simultaneously
- ✅ **Session Management**: Isolated user sessions prevent conflicts
- ✅ **Clean Architecture**: Professional, maintainable, testable code

### What You Can Do
1. **Post YouTube Comments**: Simulate natural conversations with multiple accounts
2. **Upload via Telegram**: Send videos through Telegram bot, it handles the upload
3. **Distribute Videos**: Automatically upload to multiple platforms
4. **CLI or Bot**: Choose command-line or interactive Telegram interface
5. **Track Progress**: See real-time updates during uploads and posting

---

## 📋 Prerequisites

### Required Software
- **Go 1.21+** - [Download here](https://go.dev/dl/)
- **Git** - For cloning the repository

### YouTube Setup (for comment posting)
1. **Create a Google Cloud Project**
   - Go to [Google Cloud Console](https://console.cloud.google.com/)
   - Click "New Project"
   - Enable **YouTube Data API v3** (APIs & Services → Library → Search "YouTube Data API v3")

2. **Get OAuth 2.0 Credentials**
   - Go to APIs & Services → Credentials
   - Click "Create Credentials" → "OAuth client ID"
   - Application type: "Desktop app"
   - Download the JSON file and save as `credentials.json` in project root

### Telegram Setup (optional, for bot functionality)
1. **Create a Telegram Bot**
   - Open Telegram and search for [@BotFather](https://t.me/botfather)
   - Send `/newbot` command
   - Follow instructions to create your bot
   - Copy the bot token (looks like: `123456789:ABCdefGHIjklMNOpqrsTUVwxyz`)

---

## 🛠️ Installation

```bash
# Clone the repository
git clone https://github.com/yourusername/youtube_project.git
cd youtube_project

# Install dependencies
go mod download

# Build all applications
make build
```

---

## ⚙️ Configuration

### Step-by-Step Setup

#### 1. Get Your Credentials Ready
- Place the downloaded `credentials.json` in the project root folder
- Your project folder should now have: `credentials.json`, `config.json` (we'll create this next)

#### 2. Create `config.json`

This file tells the application about your YouTube accounts and settings:

```json
{
  "youtube": {
    "credentials_file": "credentials.json",
    "tokens_directory": "tokens/youtube",
    "accounts": [
      {
        "email": "your_first_account@gmail.com",
        "token_file": "token_your_first_account@gmail.com.json"
      },
      {
        "email": "your_second_account@gmail.com",
        "token_file": "token_your_second_account@gmail.com.json"
      }
    ],
    "delay_between_comments_seconds": 60,
    "conversation_file": "conversation.json"
  },
  "telegram": {
    "bot_token": "YOUR_TELEGRAM_BOT_TOKEN_HERE"
  },
  "watcher": {
    "folder": "uploads",
    "check_interval_seconds": 10,
    "delete_after_upload": false,
    "move_to_completed": true,
    "completed_folder": "completed"
  }
}
```

**What each field means**:
- `credentials_file`: Path to your Google OAuth credentials
- `tokens_directory`: Where authenticated tokens are stored
- `accounts`: List of YouTube accounts you want to use for posting
- `delay_between_comments_seconds`: Wait time between posting comments (avoid spam detection)
- `conversation_file`: Default file with comments to post
- `bot_token`: Your Telegram bot token (optional)
- `watcher`: Settings for automatic video distribution

```bash

#### 3. Authenticate Your YouTube Accounts

Before posting comments, each YouTube account needs to be authenticated:

```bash
# Replace with your actual email
go run cmd/auth/youtube/main.go your_first_account@gmail.com

# Or use the Makefile
make run-auth EMAIL=your_first_account@gmail.com
```

**What happens**:
1. A browser window opens automatically
2. Google asks you to sign in and grant permissions
3. After approval, the token is saved to `tokens/youtube/token_your_email@gmail.com.json`
4. You see "Authentication successful!" message

**Repeat for each account** listed in your `config.json`

---

## 💬 Usage Guide

### Understanding Comment Conversations

YouTube allows 2-level comment structures:
- **Top-level comments**: Main comments on a video
- **Replies**: Responses to top-level comments (only 1 level deep)

You define conversations in JSON format with:
- `id`: Unique identifier for the comment
- `parent`: `null` for top-level, or parent comment's `id` for replies
- `account`: Which email account posts this comment
- `text`: The comment content
- `mention`: Optional @mention of another account

---

### Option A: Comment Poster (CLI)

**Best for**: One-time comment posting, testing, automation scripts

#### Step 1: Create a conversation file

Create `conversation.json`:

```json
{
  "comments": [
    {
      "id": "c1",
      "parent": null,
      "account": "your_first_account@gmail.com",
      "text": "Great video! Really helpful tutorial 👍",
      "mention": null
    },
    {
      "id": "c1_r1",
      "parent": "c1",
      "account": "your_second_account@gmail.com",
      "text": "I agree! The explanation was crystal clear.",
      "mention": "your_first_account@gmail.com"
    },
    {
      "id": "c2",
      "parent": null,
      "account": "your_second_account@gmail.com",
      "text": "Thanks for sharing this!",
      "mention": null
    }
  ]
}
```

#### Step 2: Get the YouTube video ID

From a YouTube URL like: `https://www.youtube.com/watch?v=dQw4w9WgXcQ`
The video ID is: `dQw4w9WgXcQ` (everything after `v=`)

#### Step 3: Run the poster

```bash
# Post to a video
go run cmd/poster/main.go dQw4w9WgXcQ

# Use a different conversation file
go run cmd/poster/main.go -conversation my_comments.json dQw4w9WgXcQ

# See detailed logs
go run cmd/poster/main.go -log-level debug dQw4w9WgXcQ

# Or use the Makefile
make run-poster VIDEO_ID=dQw4w9WgXcQ
```

**What happens**:
1. Loads your conversation from JSON
2. Posts top-level comments first
3. Waits (default 60 seconds between comments)
4. Posts replies to each top-level comment
5. Shows success/error for each comment

**Using Make command**:
```bash
# Post to your video
make run-poster VIDEO_ID=T1p6BjA_mks

# With custom conversation file
make run-poster VIDEO_ID=T1p6BjA_mks CONVERSATION=my_custom.json
```

---
```

This will:
1. Open your browser for Google OAuth
2. Save the token to `tokens/youtube/token_account@gmail.com.json`
3. Verify the authentication

---

## 💬 Usage

### Option A: Comment Poster (CLI)

Post a conversation to a YouTube video:

```bash
# Create conversation.json
cat > conversation.json << 'EOF'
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
EOF

# Post to a video
go run cmd/poster/main.go VIDEO_ID

# With options
go run cmd/poster/main.go -conversation custom.json VIDEO_ID
go run cmd/poster/main.go -log-level debug VIDEO_ID

# Or use the Makefile
make run-poster VIDEO_ID=dQw4w9WgXcQ
```

### Option B: Telegram Bot

Start the bot to manage both comment posting and video uploads via Telegram:

```bash
# Set bot token
export TELEGRAM_BOT_TOKEN="your_bot_token"

# Run the bot
go run cmd/bot/main.go

# Or use the Makefile
make run-bot TELEGRAM_TOKEN=your_token
```

**Bot Features**:
- ✅ **Comment Posting**: Post structured conversations to videos
- ✅ **Video Upload**: Upload videos to YouTube and TikTok
- ✅ **Progress Tracking**: Real-time progress bars
- ✅ **Multi-User Support**: Each user has isolated session
- ✅ **Parallel Processing**: Multiple users can upload simultaneously

**Comment Posting Flow**:
1. Send `/start` to the bot
2. Send your conversation JSON
3. Bot will ask for video ID
4. Send the video ID
5. Bot posts comments with live progress updates

**Video Upload Flow**:
1. Send `/upload` to start upload process
2. Send your video file (MP4 recommended)
3. Bot asks for title - send video title
4. Bot asks for description - send description
5. Bot asks for tags - send tags (comma-separated) or "skip"
6. Bot asks for privacy - send `public`, `private`, or `unlisted`
7. Bot asks for account - send your email (e.g., `account@gmail.com`)
8. Bot asks for platforms - send `youtube`, `tiktok`, or `both`
9. Bot uploads with live progress updates!

**Example Video Upload Session**:
```
You: /upload
Bot: 📹 Send me a video file...

You: [Upload video.mp4]
Bot: ✅ Video downloaded! Now send me the title

You: My Amazing Tutorial
Bot: ✅ Title set! Now send me the description

You: Learn how to code in Go
Bot: ✅ Description set! Now send me tags

You: golang, tutorial, programming
Bot: 🔒 Choose privacy: public, private, or unlisted

You: public
Bot: ✅ Privacy set! Now send account email

You: myemail@gmail.com
Bot: 🚀 Choose platforms: youtube, tiktok, or both

You: both
Bot: 📋 Upload Summary...
     ⏳ Starting upload...
     [Live progress updates]
     ✅ Upload Complete!
```

**Commands**:
- `/start` - Welcome message and help
- `/help` - Detailed usage instructions
- `/post` - Start comment posting (if you already sent JSON)
- `/upload` - Start video upload process
- `/cancel` - Cancel current operation

### Option C: Video Distributor (CLI)

Upload videos to multiple platforms directly from command line or via folder watching.

#### Direct Upload Mode (New!)

Upload a single video immediately:

```bash
# Upload to YouTube
go run cmd/distributor/main.go \
  -video path/to/video.mp4 \
  -title "My Video Title" \
  -description "My video description" \
  -tags "tag1,tag2,tag3" \
  -privacy public \
  -account myemail@gmail.com \
  -platforms youtube

# Upload to both YouTube and TikTok
go run cmd/distributor/main.go \
  -video path/to/video.mp4 \
  -title "My Video Title" \
  -description "My video description" \
  -privacy public \
  -account myemail@gmail.com \
  -platforms youtube,tiktok

# Skip tags
go run cmd/distributor/main.go \
  -video video.mp4 \
  -title "Title" \
  -description "Description" \
  -account account@gmail.com \
  -platforms youtube
```

**CLI Flags**:
- `-video` - Path to video file (required)
- `-title` - Video title (required)
- `-description` - Video description (required)
- `-account` - Account email to use (required)
- `-privacy` - Privacy setting: `public`, `private`, or `unlisted` (default: public)
- `-platforms` - Comma-separated platforms: `youtube`, `tiktok`, or `youtube,tiktok` (default: youtube)
- `-tags` - Comma-separated tags (optional)

#### Watch Mode (Automatic)

Automatically process videos from a folder:

```bash
# Run the distributor in watch mode
go run cmd/distributor/main.go

# Or use the Makefile
make run-distributor
```

**How it works**:
1. Place video files in the `uploads/` folder
2. Optionally create `video_name.json` for metadata
3. Distributor automatically uploads to configured platforms
4. Completed videos moved to `completed/` folder

**Example metadata** (`my_video.json`):
```json
{
  "title": "My Awesome Video",
  "description": "Video description here",
  "tags": ["tutorial", "youtube"],
  "platforms": ["youtube"],
  "youtube": {
    "privacy": "public",
    "account": "account1@gmail.com",
    "category_id": "22"
  }
}
```

---

## 📚 Telegram Bot: Detailed Guide

The Telegram bot provides a user-friendly interface for both comment posting and video uploading. Each user gets an isolated session, preventing conflicts when multiple people use the bot simultaneously.

### Bot Architecture

#### Session State Machine
```
idle → awaiting_video → [post comments] → idle
idle → awaiting_video_file → awaiting_title → awaiting_description 
    → awaiting_tags → awaiting_privacy → awaiting_account 
    → awaiting_platforms → [upload video] → idle
```

#### File Organization
```
bot_conversations/
├── user_123456789.json      # User 1's session data
└── user_987654321.json      # User 2's session data

uploads/
├── user_123456789/          # User 1's uploaded videos
│   └── video_1729259421.mp4
└── user_987654321/          # User 2's uploaded videos
    └── video_1729259500.mp4
```

### Feature 1: Comment Posting via Bot

**Complete Flow:**

```
Step 1: Send /start
Bot: 👋 Welcome! I can help you post comments or upload videos!

Step 2: Send conversation JSON
You: {
  "comments": [
    {"id": "c1", "parent": null, "account": "user@gmail.com", "text": "Great!"}
  ]
}
Bot: ✅ Conversation saved!
     📊 Statistics: Total: 1, Top-level: 1, Replies: 0
     🎬 Now send me the YouTube video ID

Step 3: Send video ID
You: dQw4w9WgXcQ
Bot: 🚀 Starting to post comments...
     [1/1] Posting comment: Great!
     ✅ Complete! All comments posted!
```

### Feature 2: Video Upload via Bot

**Complete Interactive Flow:**

```
Step 1: Start Upload
You: /upload
Bot: 📹 Send me a video file to upload to YouTube/TikTok!
     💡 Tip: Make sure your video is in MP4 format

Step 2: Upload Video File
You: [Upload video.mp4 - 50MB file]
Bot: 📥 Downloading video (50 MB)...
     ✅ Video downloaded!
     📝 Now send me the video *title*
     Example: My Amazing Video

Step 3: Enter Title
You: My Gaming Tutorial - Minecraft Basics
Bot: ✅ Title set: My Gaming Tutorial - Minecraft Basics
     📝 Now send me the video *description*
     Example: This is my amazing video about...

Step 4: Enter Description
You: In this tutorial, I'll show you how to build your first house in Minecraft. Perfect for beginners!
Bot: ✅ Description set!
     🏷 Now send me video *tags* (comma-separated)
     Example: gaming, tutorial, funny
     Or send *skip* to skip tags

Step 5: Enter Tags (Optional)
You: minecraft, gaming, tutorial, beginners, building
Bot: 🔒 Choose video *privacy* setting:
     1️⃣ public - Everyone can see
     2️⃣ private - Only you can see
     3️⃣ unlisted - Anyone with link can see
     Send: *public*, *private*, or *unlisted*

Step 6: Choose Privacy
You: public
Bot: ✅ Privacy set: public
     👤 Now send me the *account email* to use
     Example: myemail@gmail.com

Step 7: Enter Account Email
You: mygaming@gmail.com
Bot: 🚀 Choose *platforms* to upload to:
     1️⃣ youtube - Upload to YouTube
     2️⃣ tiktok - Upload to TikTok
     3️⃣ both - Upload to both platforms
     Send: *youtube*, *tiktok*, or *both*

Step 8: Choose Platforms
You: both
Bot: 📋 *Upload Summary*
     📹 Video: video_1729259421.mp4
     📝 Title: My Gaming Tutorial - Minecraft Basics
     📄 Description: In this tutorial, I'll show you...
     🏷 Tags: minecraft, gaming, tutorial, beginners, building
     🔒 Privacy: public
     👤 Account: mygaming@gmail.com
     🚀 Platforms: youtube, tiktok
     ⏳ Starting upload...

Step 9: Live Progress Updates
Bot: 🚀 *Uploading...*
     ```
     📊 Starting distribution for: My Gaming Tutorial
     📹 File: video_1729259421.mp4
     🚀 Platforms: [youtube tiktok]
     
     [1/2] Uploading to youtube...
     ✅ youtube upload successful! Video ID: ABC123xyz
     
     [2/2] Uploading to tiktok...
     ✅ tiktok upload successful! Video ID: TikTok-456
     ```

Step 10: Completion
Bot: ✅ *Upload Complete!*
     Your video has been uploaded successfully!
     
     📊 Check distributor logs for video URLs.
     
     Use /upload to upload another video!
```

### Bot Commands Reference

| Command | Description | Usage |
|---------|-------------|-------|
| `/start` | Welcome message and overview | `/start` |
| `/help` | Detailed instructions for all features | `/help` |
| `/post` | Resume comment posting (if JSON already sent) | `/post` |
| `/upload` | Start video upload process | `/upload` |
| `/cancel` | Cancel current operation and return to idle | `/cancel` |

### Multi-User Support

The bot handles multiple users simultaneously:

**Scenario: Two users uploading at the same time**

```
User A (ChatID: 123456789)          User B (ChatID: 987654321)
├── /upload                         ├── /upload
├── Sends video1.mp4                ├── Sends video2.mp4
├── Title: "My Video A"             ├── Title: "My Video B"
├── Uploads to YouTube              ├── Uploads to TikTok
└── No conflicts! ✅                └── No conflicts! ✅

Files created:
uploads/user_123456789/video_*.mp4
uploads/user_987654321/video_*.mp4
bot_conversations/user_123456789.json
bot_conversations/user_987654321.json
```

### Error Handling

The bot gracefully handles errors:

```
Scenario 1: Invalid Video ID
You: abc123 (invalid ID)
Bot: ❌ Failed to load conversation: invalid video ID format

Scenario 2: Missing Authentication
Bot: ❌ TikTok upload error: account not authenticated
     Please run: go run cmd/auth/youtube/main.go email@gmail.com

Scenario 3: Cancel Operation
You: /upload
You: /cancel
Bot: ✅ Operation cancelled. Back to idle.
```

### Technical Details

**Video Download Process:**
1. User uploads video to Telegram
2. Bot gets file ID from Telegram API
3. Bot downloads using `curl` to `uploads/user_{chatID}/`
4. File saved with timestamp: `video_1729259421.mp4`

**Session Persistence:**
- Sessions saved to `bot_conversations/user_{chatID}.json`
- Includes current state and partial metadata
- Survives bot restarts (if file-based storage used)
- Mutex-protected to prevent race conditions

**Progress Monitoring:**
- Bot spawns distributor as subprocess
- Captures stdout in real-time
- Parses progress lines: `[1/2]`, `✅`, `❌`
- Updates Telegram message every 2 seconds
- Shows final summary on completion

### Best Practices

1. **Video Format**: Use MP4 for maximum compatibility
2. **File Size**: Telegram supports up to 2GB, but smaller is faster
3. **Privacy Settings**: Start with `unlisted` for testing
4. **Tags**: Use 5-10 relevant tags for better discoverability
5. **Multiple Uploads**: Wait for one to complete before starting another

---

## 🏗️ Project Structure

```
youtube_project/
├── cmd/                          # Application entry points
│   ├── poster/                   # Comment posting CLI
│   ├── bot/                      # Telegram bot
│   ├── distributor/              # Video distributor
│   └── auth/youtube/             # OAuth authenticator
│
├── internal/                     # Private application code
│   ├── service/                  # Business logic
│   │   ├── youtube/             # YouTube service
│   │   ├── telegram/            # Telegram service
│   │   └── distributor/         # Distribution service
│   ├── adapter/                  # External API wrappers
│   │   └── youtube/             # YouTube API client
│   └── repository/              # Data access
│       ├── config/              # Configuration storage
│       └── conversation/        # Conversation storage
│
├── pkg/                         # Public library code
│   ├── domain/                  # Business entities
│   │   ├── comment.go
│   │   ├── account.go
│   │   ├── video.go
│   │   └── conversation.go
│   ├── errors/                  # Custom error types
│   └── logger/                  # Logging interface
│
├── config.json                  # Main configuration
├── conversation.json            # Comment conversations
├── credentials.json             # OAuth credentials
└── Makefile                     # Build commands
```

---

## 🎯 Architecture

This project follows **Clean Architecture** principles with clear separation of concerns:

### Architectural Layers

```
┌─────────────────────────────────────────────────────┐
│              Application Layer (cmd/)               │
│  Entry points: poster, bot, distributor, auth      │
└────────────────────┬────────────────────────────────┘
                     │
┌────────────────────▼────────────────────────────────┐
│            Service Layer (internal/service/)        │
│  Business Logic: youtube, telegram, distributor    │
└────────────────────┬────────────────────────────────┘
                     │
┌────────────────────▼────────────────────────────────┐
│          Adapter Layer (internal/adapter/)          │
│     External APIs: YouTube API, Telegram API       │
└────────────────────┬────────────────────────────────┘
                     │
┌────────────────────▼────────────────────────────────┐
│         Repository Layer (internal/repository/)     │
│    Data Access: config, conversation storage       │
└────────────────────┬────────────────────────────────┘
                     │
┌────────────────────▼────────────────────────────────┐
│            Domain Layer (pkg/domain/)               │
│   Pure Business Logic: Video, Comment, Account     │
└─────────────────────────────────────────────────────┘
```

### Key Components

**1. Domain Layer** (`pkg/domain/`)
- Pure business entities with no dependencies
- `Video`: Represents a video with metadata
- `Comment`: YouTube comment structure
- `Conversation`: Collection of comments
- `DistributionJob`: Multi-platform upload job
- `Account`: YouTube account information

**2. Service Layer** (`internal/service/`)
- **YouTube Service**: Comment posting, video uploads
- **Telegram Service**: Bot logic, session management
- **Distributor Service**: Multi-platform video distribution

**3. Adapter Layer** (`internal/adapter/`)
- **YouTube Client**: Wraps Google YouTube Data API v3
- Handles OAuth2 authentication
- Manages API requests and responses

**4. Repository Layer** (`internal/repository/`)
- **Config Repository**: Loads and validates `config.json`
- **Conversation Repository**: Loads conversation files
- File-based storage (easily replaceable with DB)

**5. Application Layer** (`cmd/`)
- **Poster**: CLI for comment posting
- **Bot**: Telegram bot server
- **Distributor**: Video distribution daemon
- **Auth**: YouTube authentication tool

### Data Flow Examples

#### Comment Posting Flow
```
User (CLI) 
  → cmd/poster/main.go
    → service/youtube.PostConversation()
      → adapter/youtube.PostComment()
        → YouTube Data API v3
          → Comment appears on video ✅
```

#### Video Upload via Telegram
```
User (Telegram)
  → Telegram API
    → service/telegram.handleVideoFile()
      → Downloads to uploads/user_X/
        → service/telegram.distributeVideoAsync()
          → cmd/distributor with CLI flags
            → service/distributor.DistributeVideo()
              → service/youtube.UploadVideo()
                → YouTube Data API v3
                  → Video published ✅
```

### Concurrency & Thread Safety

**Session Management:**
- Each Telegram user has isolated session
- Protected by `sync.RWMutex`
- No shared state between users

**File Organization:**
- User-specific directories: `uploads/user_{chatID}/`
- Prevents file conflicts
- Easy cleanup per user

**Parallel Uploads:**
```go
// Multiple users can upload simultaneously
User A → uploads/user_123/video.mp4 → YouTube
User B → uploads/user_456/video.mp4 → TikTok
User C → uploads/user_789/video.mp4 → Both
// All run in parallel, no conflicts! ✅
```

### Benefits of This Architecture

| Benefit | Description |
|---------|-------------|
| **Testable** | Easy to mock dependencies, unit test each layer |
| **Maintainable** | Changes in one layer don't affect others |
| **Scalable** | Add new platforms without touching existing code |
| **Professional** | Industry-standard patterns, clean code |
| **Flexible** | Swap implementations (e.g., file → database) |
| **Debuggable** | Clear boundaries, easy to trace issues |

### Design Patterns Used

1. **Repository Pattern**: Abstract data access
2. **Service Pattern**: Encapsulate business logic
3. **Adapter Pattern**: Wrap external APIs
4. **Factory Pattern**: Create service instances
5. **Strategy Pattern**: Different upload strategies per platform
6. **Observer Pattern**: Progress updates to Telegram

### Why Clean Architecture?

**Traditional Approach Problems:**
```go
// ❌ Bad: Everything mixed together
func main() {
    // Database code
    db := openDB()
    
    // Business logic
    if user.premium {
        upload()
    }
    
    // API calls
    youtube.upload()
}
```

**Clean Architecture Solution:**
```go
// ✅ Good: Clear separation
func main() {
    repo := repository.New()      // Data layer
    service := service.New(repo)  // Business layer
    handler := handler.New(service) // Application layer
}
```

### Extension Points

**Adding a New Platform (e.g., Instagram):**

1. Create domain constant:
```go
// pkg/domain/video.go
const PlatformInstagram Platform = "instagram"
```

2. Create adapter:
```go
// internal/adapter/instagram/client.go
type Client struct { /* ... */ }
func (c *Client) Upload(video *Video) error { /* ... */ }
```

3. Update distributor:
```go
// internal/service/distributor/service.go
case domain.PlatformInstagram:
    return s.uploadToInstagram(ctx, video)
```

4. Done! No changes to CLI, bot, or other platforms ✅

---

## 🔧 Development

### Build Commands

```bash
# Build all applications
make build

# Build specific command
go build ./cmd/poster
go build ./cmd/bot
go build ./cmd/distributor
go build ./cmd/auth/youtube

# Format code
make fmt

# See all available commands
make help
```

### Running with Make (Examples)

#### 1. Authenticate YouTube Account
```bash
# Using make
make run-auth EMAIL=your_account@gmail.com

# Equivalent to:
# go run cmd/auth/youtube/main.go your_account@gmail.com
```

#### 2. Post Comments to Video
```bash
# Using make with video ID
make run-poster VIDEO_ID=T1p6BjA_mks

# With custom conversation file
make run-poster VIDEO_ID=T1p6BjA_mks CONVERSATION=my_custom.json

# Equivalent to:
# go run cmd/poster/main.go T1p6BjA_mks
# go run cmd/poster/main.go -conversation my_custom.json T1p6BjA_mks
```

#### 3. Run Telegram Bot
```bash
# Using make (token from config.json)
make run-bot

# With explicit token
make run-bot TELEGRAM_TOKEN=123456789:ABCdefGHIjklMNOpqrsTUVwxyz

# Equivalent to:
# export TELEGRAM_BOT_TOKEN="your_token" && go run cmd/bot/main.go
```

#### 4. Run Video Distributor
```bash
# Using make
make run-distributor

# Equivalent to:
# go run cmd/distributor/main.go
```

### Real-World Examples

```bash
# Example 1: Authenticate two accounts
make run-auth EMAIL=account1@gmail.com
make run-auth EMAIL=account2@gmail.com

# Example 2: Post to a specific video
make run-poster VIDEO_ID=dQw4w9WgXcQ

# Example 3: Post with custom conversation
make run-poster VIDEO_ID=T1p6BjA_mks CONVERSATION=promotion.json

# Example 4: Build and run bot
make build
./bot

# Example 5: Quick development cycle
make fmt          # Format code
make build        # Build all
make run-poster VIDEO_ID=your_video_id
```

### Adding a New Platform

1. Create adapter in `internal/adapter/newplatform/`
2. Implement upload logic
3. Add to `internal/service/distributor/service.go`
4. Update config and domain models

---

## 🧪 Troubleshooting

### Common Issues and Solutions

#### Authentication Issues

**Error: "OAuth credentials not found"**
```bash
# Solution: Download credentials from Google Cloud Console
# 1. Go to console.cloud.google.com
# 2. Navigate to APIs & Services → Credentials
# 3. Download OAuth 2.0 Client ID as JSON
# 4. Save as credentials.json in project root
```

**Error: "Token file not found"**
```bash
# Solution: Authenticate the account
go run cmd/auth/youtube/main.go your@email.com

# Token will be saved to:
# tokens/youtube/token_your@email.com.json
```

**Error: "redirect_uri_mismatch"**
```bash
# Solution: Check credentials.json has correct redirect URI
# Should be: "http://localhost:8080"
# Edit credentials.json:
{
  "installed": {
    "redirect_uris": ["http://localhost:8080"]
  }
}
```

#### Comment Posting Issues

**Error: "Invalid video ID"**
```bash
# Solution: Extract correct video ID from URL
# From: https://www.youtube.com/watch?v=dQw4w9WgXcQ
# Use: dQw4w9WgXcQ (part after v=)
```

**Error: "Comment post failed: 400"**
```bash
# Solution: Check comment structure
# Top-level comments: parent must be null
# Replies: parent must be valid comment ID
# Make sure you're using CommentThreads for top-level
```

**Error: "YouTube API quota exceeded"**
```bash
# Explanation: YouTube has daily limits
# - 10,000 units per day
# - 1 comment ≈ 50 units
# - Max ~200 comments/day per project

# Solutions:
# 1. Wait 24 hours for quota reset
# 2. Create multiple Google Cloud projects
# 3. Use multiple accounts to distribute load
```

#### Telegram Bot Issues

**Error: "Bot not responding"**
```bash
# Check 1: Verify token is set
echo $TELEGRAM_BOT_TOKEN

# Check 2: Test token with BotFather
# Message @BotFather in Telegram: /mybots → API Token

# Check 3: Run bot with debug logging
go run cmd/bot/main.go
# Look for "Bot is running" message
```

**Error: "Video download failed"**
```bash
# Solution: Install curl (required for downloads)
# macOS: brew install curl
# Linux: sudo apt-get install curl
# Verify: curl --version
```

**Bot stuck in state**
```bash
# Solution: Send /cancel to reset
# Or delete session file:
rm bot_conversations/user_YOUR_CHAT_ID.json
# Restart bot
```

#### Video Upload Issues

**Error: "TikTok upload failed"**
```bash
# Solution: Setup TiktokAutoUploader
cd TiktokAutoUploader
python3 -m venv venv
source venv/bin/activate
pip install -r requirements.txt

# Follow QUICK_SETUP.md for TikTok authentication
```

**Error: "Video file not found"**
```bash
# Check file path
ls -la uploads/user_*/

# Verify distributor has access
chmod 755 uploads/
chmod 644 uploads/user_*/*.mp4
```

**Error: "Account not authenticated"**
```bash
# Solution: Authenticate before uploading
go run cmd/auth/youtube/main.go account@gmail.com

# Verify token exists:
ls tokens/youtube/token_account@gmail.com.json
```

#### Build/Compilation Issues

**Error: "package not found"**
```bash
# Solution: Download dependencies
go mod download
go mod tidy
```

**Error: "undefined: tgbotapi"**
```bash
# Solution: Install Telegram bot API
go get github.com/go-telegram-bot-api/telegram-bot-api/v5
```

#### Runtime Issues

**Error: "Config validation failed"**
```json
// Solution: Check config.json structure
{
  "youtube": {
    "credentials_file": "credentials.json",  // ✅ Required
    "tokens_directory": "tokens/youtube",    // ✅ Required
    "accounts": [                            // ✅ Must have at least 1
      {
        "email": "user@gmail.com",           // ✅ Valid email
        "token_file": "token_user@gmail.com.json"  // ✅ Filename
      }
    ]
  }
}
```

**Error: "Context deadline exceeded"**
```bash
# Explanation: Network timeout or slow API response
# Solution: Check internet connection
# Retry the operation
# If persists, check Google Cloud API status
```

### Debug Mode

Enable verbose logging for troubleshooting:

```bash
# Comment Poster with debug
go run cmd/poster/main.go -log-level debug VIDEO_ID

# You'll see detailed logs:
# - API requests/responses
# - Comment processing steps
# - Error stack traces
```

### Useful Debug Commands

```bash
# Check Go version
go version  # Should be 1.21+

# Verify dependencies
go list -m all

# Check for compilation errors
go build ./...

# Run tests (if any)
go test ./...

# Check file permissions
ls -la credentials.json
ls -la tokens/youtube/
ls -la uploads/

# View recent logs
# (If you implement file logging)
tail -f logs/bot.log
```

### Getting Help

If you're stuck:
1. Check error message carefully
2. Search this README for the error
3. Check Google Cloud Console for API issues
4. Verify all files are in correct locations
5. Try running with debug mode enabled

---

## 🔐 Security Best Practices

### Protect Sensitive Files

**Never commit these to Git:**
```bash
# Add to .gitignore
credentials.json          # OAuth credentials
config.json              # May contain tokens
tokens/                  # OAuth tokens for accounts
bot_conversations/       # User session data
uploads/                 # User uploaded videos
*.mp4                   # Video files
.env                    # Environment variables
```

**Recommended `.gitignore`:**
```gitignore
# Credentials and Tokens
credentials.json
tokens/
*.token
config.json

# User Data
bot_conversations/
uploads/
completed/

# Build artifacts
bot
poster
distributor
*.exe

# IDE
.vscode/
.idea/
*.swp

# OS
.DS_Store
Thumbs.db
```

### OAuth Security

**Best Practices:**
1. **Use OAuth 2.0**, not API keys
2. **Rotate credentials** if exposed
3. **Limit OAuth scopes** to only what's needed
4. **Store tokens securely**, never in code
5. **Use environment variables** for production

**OAuth Scopes Used:**
```
https://www.googleapis.com/auth/youtube.force-ssl
```
This provides full access to YouTube account. Only grant to trusted applications.

### Telegram Bot Security

**Protect Your Bot Token:**
```bash
# ❌ Bad: Hardcoded in code
token := "123456789:ABCdef..."

# ✅ Good: Environment variable
token := os.Getenv("TELEGRAM_BOT_TOKEN")

# ✅ Better: Config file (gitignored)
token := config.Telegram.BotToken
```

**Rate Limiting:**
- Implement per-user rate limits
- Prevent spam uploads
- Add cooldown between operations

**Validate User Input:**
```go
// Example validation in bot
if len(title) > 100 {
    return errors.New("title too long")
}
if !isValidEmail(account) {
    return errors.New("invalid email")
}
```

### API Quota Management

**YouTube API Limits:**
- 10,000 units per day per project
- Comment insert: 50 units
- Video upload: 1,600 units
- Quota resets at midnight Pacific Time

**Strategies:**
1. **Multiple Projects**: Create 2-3 Google Cloud projects
2. **Multiple Accounts**: Rotate between YouTube accounts
3. **Delay Requests**: Wait 60+ seconds between comments
4. **Monitor Quota**: Check Cloud Console regularly
5. **Request Increase**: Apply for higher quota if needed

### Data Privacy

**User Data Handling:**
- Store only necessary information
- Delete old session files regularly
- Don't log sensitive information
- Implement data retention policies

**Video Files:**
```bash
# Cleanup old uploads automatically
find uploads/ -name "*.mp4" -mtime +7 -delete

# Or manual cleanup
rm -rf uploads/user_*/video_*.mp4
```

### Production Deployment

**Environment Variables:**
```bash
# .env file (not committed)
TELEGRAM_BOT_TOKEN=your_token
YOUTUBE_CREDENTIALS_PATH=/secure/path/credentials.json
CONFIG_PATH=/secure/path/config.json
```

**Running as Service:**
```bash
# Use systemd or supervisor
# Run with limited permissions
# Log to secure location
# Enable log rotation
```

**Monitoring:**
- Log failed uploads/posts
- Alert on quota exhaustion
- Monitor disk usage (uploads folder)
- Track API error rates

### Code Security

**Input Validation:**
```go
// Validate all user inputs
func validateVideoID(id string) error {
    if len(id) != 11 {
        return errors.New("invalid video ID length")
    }
    if !regexp.MustCompile("^[a-zA-Z0-9_-]+$").MatchString(id) {
        return errors.New("invalid video ID format")
    }
    return nil
}
```

**Error Handling:**
```go
// Don't expose sensitive info in errors
// ❌ Bad
return fmt.Errorf("failed with token %s", token)

// ✅ Good
return errors.New("authentication failed")
```

---

## ⚠️ Limitations & Considerations

### Technical Limitations

**YouTube API:**
- Comment depth limited to 2 levels (1 top-level + 1 reply)
- API quota: 10,000 units/day per project
  - Comment insert: ~50 units
  - Video upload: ~1,600 units
  - Max ~200 comments/day or ~6 video uploads/day
- Quota resets at midnight Pacific Time
- Rate limiting: Recommended 60+ seconds between comments

**Telegram Bot:**
- File upload size: 2GB maximum (Telegram limitation)
- Video processing time depends on file size
- Concurrent uploads limited by system resources
- Message edit rate: Max 30 edits per minute per message

**TikTok:**
- Requires TiktokAutoUploader setup
- Cookie-based authentication may expire
- Platform restrictions apply
- No official API used (may break with TikTok updates)

### Legal & Ethical Considerations

**YouTube Terms of Service:**
- This tool should be used responsibly
- Don't spam or manipulate metrics
- Don't post misleading comments
- Don't impersonate others
- Respect community guidelines

**Best Practices:**
- Use realistic delays between actions
- Don't automate engagement farming
- Provide genuine, helpful comments
- Respect copyright and content policies
- Monitor for policy changes

### Performance Considerations

**Resource Usage:**
```
CPU: Low (Go is efficient)
Memory: ~50-100MB per instance
Disk: Depends on video uploads
Network: API calls + video uploads
```

**Scaling:**
- Bot handles ~10-50 concurrent users comfortably
- Video uploads are I/O bound
- Consider rate limiting for production
- Monitor disk usage (uploads folder)

---

## 🚀 Future Enhancements

### Potential Features

**User Requested:**
- [ ] Video compression/optimization before upload
- [ ] Thumbnail selection and upload
- [ ] Scheduled uploads (cron-like)
- [ ] Batch upload multiple videos
- [ ] Upload history and analytics
- [ ] Video preview before uploading
- [ ] Custom TikTok settings (duet, comment, stitch)

**Architecture Improvements:**
- [ ] Database for session storage (PostgreSQL/MongoDB)
- [ ] Redis for caching and rate limiting
- [ ] Webhook support for Telegram
- [ ] Metrics and monitoring (Prometheus)
- [ ] Distributed queue for uploads (RabbitMQ)
- [ ] Docker containerization
- [ ] CI/CD pipeline

**Additional Platforms:**
- [ ] Instagram (Reels/Feed)
- [ ] Facebook
- [ ] Twitter/X
- [ ] Vimeo
- [ ] Dailymotion

**Enhanced Features:**
- [ ] Video editing (trim, merge, effects)
- [ ] Subtitle generation
- [ ] Automatic tagging using AI
- [ ] Content moderation
- [ ] Analytics dashboard
- [ ] Multi-language support

---

## 📚 Complete Example Walkthrough

### End-to-End Tutorial

This section walks you through using all features of the project.

#### Step 1: Initial Setup (15 minutes)

```bash
# Clone repository
git clone https://github.com/yourusername/youtube_project.git
cd youtube_project

# Install dependencies
go mod download

# Build all apps
make build

# Verify builds
ls -la bot poster distributor
```

#### Step 2: Configure YouTube API (10 minutes)

1. Visit [Google Cloud Console](https://console.cloud.google.com/)
2. Create new project: "YouTube Automation"
3. Enable "YouTube Data API v3"
4. Create OAuth 2.0 credentials (Desktop app)
5. Download as `credentials.json`
6. Place in project root

#### Step 3: Create Configuration (5 minutes)

```bash
# Create config.json
cat > config.json << 'EOF'
{
  "youtube": {
    "credentials_file": "credentials.json",
    "tokens_directory": "tokens/youtube",
    "accounts": [
      {
        "email": "your_account@gmail.com",
        "token_file": "token_your_account@gmail.com.json"
      }
    ],
    "delay_between_comments_seconds": 60,
    "conversation_file": "conversation.json"
  },
  "telegram": {
    "bot_token": ""
  },
  "watcher": {
    "folder": "uploads",
    "check_interval_seconds": 10,
    "delete_after_upload": false,
    "move_to_completed": true,
    "completed_folder": "completed"
  }
}
EOF
```

#### Step 4: Authenticate YouTube Account (2 minutes)

```bash
# Authenticate
go run cmd/auth/youtube/main.go your_account@gmail.com

# Browser opens → Sign in → Grant permissions
# Token saved to: tokens/youtube/token_your_account@gmail.com.json
```

#### Step 5: Test Comment Posting (5 minutes)

```bash
# Create test conversation
cat > test_conversation.json << 'EOF'
{
  "comments": [
    {
      "id": "c1",
      "parent": null,
      "account": "your_account@gmail.com",
      "text": "Great tutorial! Thanks for sharing 👍",
      "mention": null
    }
  ]
}
EOF

# Post to a video (use your own video ID)
go run cmd/poster/main.go -conversation test_conversation.json YOUR_VIDEO_ID

# Watch the output:
# ✅ Posted comment: c1
# 🎉 Successfully posted 1 comments
```

#### Step 6: Setup Telegram Bot (10 minutes)

```bash
# 1. Create bot with @BotFather in Telegram
# Send: /newbot
# Follow prompts, get token: 123456789:ABCdef...

# 2. Add token to config.json
# Edit config.json → "bot_token": "YOUR_TOKEN"

# 3. Start bot
export TELEGRAM_BOT_TOKEN="YOUR_TOKEN"
go run cmd/bot/main.go

# 4. Message your bot: /start
```

#### Step 7: Upload Video via Telegram (10 minutes)

```telegram
You: /upload
Bot: 📹 Send me a video file...

You: [Upload test_video.mp4]
Bot: ✅ Video downloaded! Send title

You: My Test Upload
Bot: ✅ Title set! Send description

You: Testing the upload feature
Bot: 🏷 Send tags or skip

You: test, tutorial
Bot: 🔒 Choose privacy

You: unlisted
Bot: 👤 Send account email

You: your_account@gmail.com
Bot: 🚀 Choose platforms

You: youtube
Bot: 📋 Upload Summary... Starting upload...
     [Progress bar updates]
     ✅ Upload Complete!
```

#### Step 8: Verify Upload

1. Go to [YouTube Studio](https://studio.youtube.com)
2. Check Videos section
3. Find your uploaded video
4. Video should be "unlisted" as specified

### Congratulations! 🎉

You've successfully:
- ✅ Set up the entire project
- ✅ Authenticated YouTube account
- ✅ Posted comments via CLI
- ✅ Created Telegram bot
- ✅ Uploaded video via bot

---

## 📖 API Reference

### Domain Models

```go
// Video represents a video to be uploaded
type Video struct {
    FilePath    string       // Path to video file
    Title       string       // Video title
    Description string       // Video description
    Tags        []string     // Video tags
    Privacy     VideoPrivacy // public/private/unlisted
    CategoryID  string       // YouTube category
    AccountID   string       // Account email
}

// Comment represents a YouTube comment
type Comment struct {
    ID      string  // Unique identifier
    Parent  *string // Parent ID (nil for top-level)
    Account string  // Account email
    Text    string  // Comment text
    Mention *string // @mention (optional)
}

// Conversation holds multiple comments
type Conversation struct {
    Comments []Comment
}

// DistributionJob manages multi-platform upload
type DistributionJob struct {
    Video     *Video
    Platforms []Platform
    Status    JobStatus
    Results   map[Platform]DistributionResult
}
```

### Service Interfaces

```go
// YouTube Service
type YouTubeService interface {
    PostConversation(ctx context.Context, conv *Conversation, videoID string) error
    UploadVideo(ctx context.Context, video *Video) (string, error)
}

// Telegram Service
type TelegramService interface {
    Start(ctx context.Context) error
    Stop(ctx context.Context) error
    SendMessage(ctx context.Context, chatID int64, message string) error
}

// Distributor Service
type DistributorService interface {
    DistributeVideo(ctx context.Context, job *DistributionJob) error
    WatchFolder(ctx context.Context) error
    Stop(ctx context.Context) error
}
```

---

## 🤝 Contributing

Contributions are welcome! Here's how:

### Getting Started

1. Fork the repository
2. Create feature branch: `git checkout -b feature/amazing-feature`
3. Make your changes
4. Run tests: `go test ./...`
5. Format code: `make fmt`
6. Commit: `git commit -m 'Add amazing feature'`
7. Push: `git push origin feature/amazing-feature`
8. Open Pull Request

### Code Style

- Follow [Effective Go](https://golang.org/doc/effective_go)
- Use meaningful variable names
- Add comments for exported functions
- Keep functions small and focused
- Write tests for new features

### Areas for Contribution

- Documentation improvements
- Bug fixes
- New platform integrations
- Performance optimizations
- UI/UX enhancements
- Test coverage

---

## 📄 License

This project is for educational purposes. Please respect:
- YouTube Terms of Service
- Telegram Bot Terms
- Platform usage policies
- Rate limits and quotas
- Copyright and content rights

---

## 🙏 Acknowledgments

### Technologies Used
- [Go Programming Language](https://golang.org/) - Main language
- [Google YouTube Data API v3](https://developers.google.com/youtube/v3) - YouTube integration
- [Telegram Bot API](https://core.telegram.org/bots/api) - Bot functionality
- [telegram-bot-api/v5](https://github.com/go-telegram-bot-api/telegram-bot-api) - Go Telegram library
- [TiktokAutoUploader](https://github.com/makiisthenes/TiktokAutoUploader) - TikTok integration

### Architecture Inspiration
- Clean Architecture by Uncle Bob Martin
- Domain-Driven Design principles
- Go project layout standards

### Special Thanks
- Google Cloud Platform for API access
- Telegram for bot platform
- Open source community

---

## 📞 Support & Contact

- **Issues**: [GitHub Issues](https://github.com/yourusername/youtube_project/issues)
- **Discussions**: [GitHub Discussions](https://github.com/yourusername/youtube_project/discussions)
- **Documentation**: This README and inline code comments

---

## 📊 Project Stats

- **Language**: Go 1.21+
- **Architecture**: Clean Architecture
- **Platforms**: YouTube, TikTok
- **Interfaces**: CLI, Telegram Bot
- **Features**: 4 main applications
- **Lines of Code**: ~3,000+ lines

---

**Made with ❤️ for automation enthusiasts**

*Last Updated: October 2025*

---
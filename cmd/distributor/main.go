package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/alim7007/youtube_project/internal/config"
	"github.com/alim7007/youtube_project/internal/tiktok"
	"github.com/alim7007/youtube_project/internal/youtube"
)

type VideoConfig struct {
	Title       string   `json:"title"`
	Description string   `json:"description"`
	Tags        []string `json:"tags"`
	Platforms   []string `json:"platforms"` // ["youtube", "tiktok"]
	YouTube     struct {
		Privacy    string `json:"privacy"`     // "public", "private", "unlisted"
		Account    string `json:"account"`     // Email of YouTube account
		CategoryID string `json:"category_id"` // YouTube category
	} `json:"youtube"`
	TikTok struct {
		Privacy       string `json:"privacy"`        // "PUBLIC_TO_EVERYONE", "SELF_ONLY"
		DisableComment bool   `json:"disable_comment"`
		DisableDuet    bool   `json:"disable_duet"`
		DisableStitch  bool   `json:"disable_stitch"`
	} `json:"tiktok"`
}

func validateSetup(cfg *config.Config) error {
	// Check YouTube credentials
	if _, err := os.Stat(cfg.YouTube.CredentialsFile); err != nil {
		return fmt.Errorf("YouTube credentials not found: %s", cfg.YouTube.CredentialsFile)
	}

	// Check at least one YouTube account
	if len(cfg.YouTube.Accounts) == 0 {
		return fmt.Errorf("no YouTube accounts configured")
	}

	// Check TikTok token
	tiktokToken := "tokens/tiktok/token_sandbox.json"
	if _, err := os.Stat(tiktokToken); err != nil {
		return fmt.Errorf("TikTok token not found. Run: go run cmd/auth/tiktok/main.go sandbox")
	}

	return nil
}

func main() {
	fmt.Println("🚀 Multi-Platform Video Distributor")
	fmt.Println(strings.Repeat("=", 70))

	// Load config
	cfg, err := config.Load("config.json")
	if err != nil {
		log.Fatalf("❌ Failed to load config: %v", err)
	}

	// Validate setup
	if err := validateSetup(cfg); err != nil {
		log.Fatalf("❌ Setup validation failed: %v", err)
	}
	fmt.Println("✅ All credentials validated")

	uploadsDir := cfg.Watcher.Folder
	completedDir := cfg.Watcher.CompletedFolder
	checkInterval := time.Duration(cfg.Watcher.CheckIntervalSeconds) * time.Second

	// Create directories
	os.MkdirAll(uploadsDir, 0755)
	os.MkdirAll(completedDir, 0755)

	fmt.Printf("\n📂 Watching: %s\n", uploadsDir)
	fmt.Printf("✅ Completed: %s\n", completedDir)
	fmt.Printf("⏱️  Check interval: %v\n", checkInterval)
	fmt.Println(strings.Repeat("=", 70))

	// Watch loop
	for {
		files, err := os.ReadDir(uploadsDir)
		if err != nil {
			log.Printf("⚠️  Error reading directory: %v", err)
			time.Sleep(checkInterval)
			continue
		}

		for _, file := range files {
			if file.IsDir() {
				continue
			}

			filename := file.Name()
			ext := strings.ToLower(filepath.Ext(filename))

			// Look for video + JSON pair
			if ext == ".json" {
				videoBase := strings.TrimSuffix(filename, ".json")
				videoFile := findVideoFile(uploadsDir, videoBase)

				if videoFile != "" {
					fmt.Printf("\n📹 Found video pair: %s\n", videoBase)
					processVideo(uploadsDir, completedDir, videoFile, filename, cfg)
				}
			}
		}

		time.Sleep(checkInterval)
	}
}

func findVideoFile(dir, base string) string {
	videoExts := []string{".mp4", ".mov", ".avi", ".mkv", ".webm"}
	for _, ext := range videoExts {
		path := filepath.Join(dir, base+ext)
		if _, err := os.Stat(path); err == nil {
			return base + ext
		}
	}
	return ""
}

func processVideo(uploadsDir, completedDir, videoFile, configFile string, globalCfg *config.Config) {
	videoPath := filepath.Join(uploadsDir, videoFile)
	configPath := filepath.Join(uploadsDir, configFile)

	// Load video config
	configData, err := os.ReadFile(configPath)
	if err != nil {
		log.Printf("❌ Failed to read config %s: %v", configFile, err)
		return
	}

	var videoCfg VideoConfig
	if err := json.Unmarshal(configData, &videoCfg); err != nil {
		log.Printf("❌ Failed to parse config %s: %v", configFile, err)
		return
	}

	fmt.Printf("\n📝 Title: %s\n", videoCfg.Title)
	fmt.Printf("🎯 Platforms: %v\n", videoCfg.Platforms)
	fmt.Println(strings.Repeat("-", 70))

	results := make(map[string]string)

	// Upload to each platform
	for _, platform := range videoCfg.Platforms {
		switch strings.ToLower(platform) {
		case "youtube":
			fmt.Println("\n📺 Uploading to YouTube...")
			videoID, err := uploadToYouTube(videoPath, videoCfg, globalCfg)
			if err != nil {
				log.Printf("❌ YouTube upload failed: %v", err)
				results["youtube"] = "FAILED: " + err.Error()
			} else {
				url := youtube.GetVideoURL(videoID)
				fmt.Printf("✅ YouTube: %s\n", url)
				results["youtube"] = url
			}

		case "tiktok":
			fmt.Println("\n🎵 Uploading to TikTok...")
			publishID, err := uploadToTikTok(videoPath, videoCfg, globalCfg)
			if err != nil {
				log.Printf("❌ TikTok upload failed: %v", err)
				results["tiktok"] = "FAILED: " + err.Error()
			} else {
				fmt.Printf("✅ TikTok: Publish ID %s\n", publishID)
				results["tiktok"] = publishID
			}
		}
	}

	// Save results
	saveResults(completedDir, videoFile, results)

	// Move files to completed
	if globalCfg.Watcher.MoveToCompleted {
		moveToCompleted(uploadsDir, completedDir, videoFile)
		moveToCompleted(uploadsDir, completedDir, configFile)
	}

	fmt.Println(strings.Repeat("=", 70))
}

func uploadToYouTube(videoPath string, videoCfg VideoConfig, globalCfg *config.Config) (string, error) {
	// Find account
	var accountEmail string
	var tokenFile string
	for _, acc := range globalCfg.YouTube.Accounts {
		if videoCfg.YouTube.Account == "" || acc.Email == videoCfg.YouTube.Account {
			accountEmail = acc.Email
			tokenFile = filepath.Join(globalCfg.YouTube.TokensDirectory, acc.TokenFile)
			break
		}
	}

	if tokenFile == "" {
		return "", fmt.Errorf("no YouTube account configured")
	}

	fmt.Printf("   Account: %s\n", accountEmail)

	// Create client
	client, err := youtube.NewClient(globalCfg.YouTube.CredentialsFile, tokenFile, accountEmail)
	if err != nil {
		return "", err
	}

	// Prepare metadata
	metadata := youtube.VideoMetadata{
		Title:       videoCfg.Title,
		Description: videoCfg.Description,
		Tags:        videoCfg.Tags,
		CategoryID:  videoCfg.YouTube.CategoryID,
		Privacy:     videoCfg.YouTube.Privacy,
	}

	// Upload
	return client.UploadVideo(videoPath, metadata)
}

func uploadToTikTok(videoPath string, videoCfg VideoConfig, globalCfg *config.Config) (string, error) {
	// Use sandbox token
	tokenPath := "tokens/tiktok/token_sandbox.json"
	
	client, err := tiktok.NewClient(tokenPath)
	if err != nil {
		return "", err
	}

	// Prepare metadata
	metadata := tiktok.VideoMetadata{
		Title:          videoCfg.Title,
		Description:    videoCfg.Description,
		PrivacyLevel:   videoCfg.TikTok.Privacy,
		DisableComment: videoCfg.TikTok.DisableComment,
		DisableDuet:    videoCfg.TikTok.DisableDuet,
		DisableStitch:  videoCfg.TikTok.DisableStitch,
	}

	// Upload
	return client.UploadVideo(videoPath, metadata)
}

func saveResults(completedDir, videoFile string, results map[string]string) {
	resultsFile := strings.TrimSuffix(videoFile, filepath.Ext(videoFile)) + "_results.json"
	resultsPath := filepath.Join(completedDir, resultsFile)

	data, _ := json.MarshalIndent(results, "", "  ")
	os.WriteFile(resultsPath, data, 0644)
}

func moveToCompleted(uploadsDir, completedDir, filename string) {
	src := filepath.Join(uploadsDir, filename)
	dst := filepath.Join(completedDir, filename)
	os.Rename(src, dst)
}
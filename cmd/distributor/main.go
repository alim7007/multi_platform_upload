package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/alim7007/youtube_project/internal/config"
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

	// Watch loop with memory-safe tracking
	type ProcessedFile struct {
		Timestamp time.Time
		Success   bool
	}
	processedFiles := make(map[string]ProcessedFile)
	
	// Cleanup goroutine - removes old entries every hour
	go func() {
		ticker := time.NewTicker(1 * time.Hour)
		defer ticker.Stop()
		for range ticker.C {
			cutoff := time.Now().Add(-24 * time.Hour)
			for key, pf := range processedFiles {
				if pf.Timestamp.Before(cutoff) {
					delete(processedFiles, key)
					fmt.Printf("🧹 Cleaned up old entry: %s\n", key)
				}
			}
		}
	}()
	
	for {
		files, err := os.ReadDir(uploadsDir)
		if err != nil {
			log.Printf("⚠️  Error reading directory: %v", err)
			time.Sleep(checkInterval)
			continue
		}

		foundNew := false

		for _, file := range files {
			if file.IsDir() {
				continue
			}

			filename := file.Name()
			ext := strings.ToLower(filepath.Ext(filename))

			// Look for video + JSON pair
			if ext == ".json" {
				videoBase := strings.TrimSuffix(filename, ".json")

				// Skip if already processed recently
				if pf, exists := processedFiles[videoBase]; exists {
					// If successful, skip forever
					// If failed, retry after 1 hour
					if pf.Success || time.Since(pf.Timestamp) < 1*time.Hour {
						continue
					}
				}
				
				videoFile := findVideoFile(uploadsDir, videoBase)

				if videoFile != "" {
					fmt.Printf("\n📹 Found video pair: %s\n", videoBase)
					
					// Validate file size (max 2GB)
					videoPath := filepath.Join(uploadsDir, videoFile)
					info, err := os.Stat(videoPath)
					if err == nil && info.Size() > 2*1024*1024*1024 {
						fmt.Printf("⚠️  Skipping %s: file too large (%.1f GB)\n", 
							videoFile, float64(info.Size())/(1024*1024*1024))
						processedFiles[videoBase] = ProcessedFile{
							Timestamp: time.Now(),
							Success:   false,
						}
						continue
					}
					
					success := processVideo(uploadsDir, completedDir, videoFile, filename, cfg)
					processedFiles[videoBase] = ProcessedFile{
						Timestamp: time.Now(),
						Success:   success,
					}
					foundNew = true
				}
			}
		}

		if !foundNew {
			fmt.Printf("\r⏳ Watching... (checked at %s)", time.Now().Format("15:04:05"))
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

func processVideo(uploadsDir, completedDir, videoFile, configFile string, globalCfg *config.Config) bool {
	videoPath := filepath.Join(uploadsDir, videoFile)
	configPath := filepath.Join(uploadsDir, configFile)

	// Load video config
	configData, err := os.ReadFile(configPath)
	if err != nil {
		log.Printf("❌ Failed to read config %s: %v", configFile, err)
		return false // ✅ FIXED: return false on error
	}

	var videoCfg VideoConfig
	if err := json.Unmarshal(configData, &videoCfg); err != nil {
		log.Printf("❌ Failed to parse config %s: %v", configFile, err)
		return false // ✅ FIXED: return false on error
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

	// Check if any platform succeeded
	anySuccess := false
	for _, result := range results {
		if !strings.HasPrefix(result, "FAILED:") {
			anySuccess = true
			break
		}
	}

	// Save results
	saveResults(completedDir, videoFile, results)

	// Handle completed files based on config
	if globalCfg.Watcher.DeleteAfterUpload {
		if err := os.Remove(videoPath); err != nil {
			log.Printf("⚠️  Failed to delete %s: %v", videoFile, err)
		} else {
			fmt.Printf("🗑️  Deleted: %s\n", videoFile)
		}
		
		if err := os.Remove(configPath); err != nil {
			log.Printf("⚠️  Failed to delete %s: %v", configFile, err)
		} else {
			fmt.Printf("🗑️  Deleted: %s\n", configFile)
		}
	} else if globalCfg.Watcher.MoveToCompleted {
		moveToCompleted(uploadsDir, completedDir, videoFile)
		moveToCompleted(uploadsDir, completedDir, configFile)
		fmt.Printf("📁 Moved to: %s\n", completedDir)
	}

	fmt.Println(strings.Repeat("=", 70))
	
	return anySuccess // ✅ FIXED: return at the end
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
	madeForKids := false
	metadata := youtube.VideoMetadata{
		Title:       videoCfg.Title,
		Description: videoCfg.Description,
		Tags:        videoCfg.Tags,
		CategoryID:  videoCfg.YouTube.CategoryID,
		Privacy:     videoCfg.YouTube.Privacy,
		MadeForKids: &madeForKids, // Explicitly set to false
	}

	// Upload
	return client.UploadVideo(videoPath, metadata)
}

func uploadToTikTok(videoPath string, videoCfg VideoConfig, globalCfg *config.Config) (string, error) {
	fmt.Println("   Using TikTok Auto Uploader...")
	
	// Get absolute paths
	absVideoPath, err := filepath.Abs(videoPath)
	if err != nil {
		return "", fmt.Errorf("failed to get absolute video path: %w", err)
	}
	
	// Get absolute path to TikTok uploader directory
	uploaderDir, err := filepath.Abs("TiktokAutoUploader")
	if err != nil {
		return "", fmt.Errorf("failed to get uploader directory: %w", err)
	}
	
	// Use exact Python path that worked before
	pythonExe := filepath.Join(uploaderDir, "venv/bin/python3.12")
	
	// Check if Python executable exists
	if _, err := os.Stat(pythonExe); err != nil {
		return "", fmt.Errorf("TikTok uploader not found at %s\nMake sure TikTok uploader is set up correctly", pythonExe)
	}
	
	// Combine title and description for TikTok caption
	caption := videoCfg.Title
	if videoCfg.Description != "" {
		caption = videoCfg.Title + "\n\n" + videoCfg.Description
	}
	
	// Build command (exactly as before, but with username from config)
	cmd := exec.Command(
		pythonExe,
		"cli.py",
		"upload",
		"--user", globalCfg.TikTok.Username,
		"-v", absVideoPath,
		"-t", caption,
	)
	
	// Set working directory
	cmd.Dir = uploaderDir
	
	// Capture output
	output, err := cmd.CombinedOutput()
	fmt.Printf("   %s\n", string(output))
	
	if err != nil {
		return "", fmt.Errorf("upload failed: %w", err)
	}
	
	return "uploaded", nil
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
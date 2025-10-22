package distributor

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/alim7007/youtube_project/internal/repository/config"
	"github.com/alim7007/youtube_project/internal/service/youtube"
	"github.com/alim7007/youtube_project/pkg/domain"
	"github.com/alim7007/youtube_project/pkg/errors"
	"github.com/alim7007/youtube_project/pkg/logger"
)

// Service implements DistributorService interface.
type Service struct {
	config        *config.Config
	youtubeService *youtube.Service
	logger        logger.Logger
	watchFolder   string
	completedFolder string
	checkInterval time.Duration
	deleteAfterUpload bool
	moveToCompleted bool
	processedFiles map[string]ProcessedFile
}

// ProcessedFile tracks processed video files.
type ProcessedFile struct {
	Timestamp time.Time
	Success   bool
}

// VideoMetadata represents the metadata JSON for a video.
type VideoMetadata struct {
	Title       string   `json:"title"`
	Description string   `json:"description"`
	Tags        []string `json:"tags"`
	Platforms   []string `json:"platforms"`
	YouTube     struct {
		Privacy    string `json:"privacy"`
		Account    string `json:"account"`
		CategoryID string `json:"category_id"`
	} `json:"youtube"`
	TikTok struct {
		Privacy       string `json:"privacy"`
		DisableComment bool   `json:"disable_comment"`
		DisableDuet    bool   `json:"disable_duet"`
		DisableStitch  bool   `json:"disable_stitch"`
	} `json:"tiktok"`
}

// NewService creates a new distributor service.
func NewService(cfg *config.Config, ytService *youtube.Service, log logger.Logger) (*Service, error) {
	if log == nil {
		log = logger.New()
	}

	return &Service{
		config:            cfg,
		youtubeService:    ytService,
		logger:            log,
		watchFolder:       cfg.Watcher.Folder,
		completedFolder:   cfg.Watcher.CompletedFolder,
		checkInterval:     time.Duration(cfg.Watcher.CheckIntervalSeconds) * time.Second,
		deleteAfterUpload: cfg.Watcher.DeleteAfterUpload,
		moveToCompleted:   cfg.Watcher.MoveToCompleted,
		processedFiles:    make(map[string]ProcessedFile),
	}, nil
}

// WatchFolder watches a folder for new videos and distributes them.
func (s *Service) WatchFolder(ctx context.Context) error {
	// Create directories
	if err := os.MkdirAll(s.watchFolder, 0755); err != nil {
		return errors.Wrap(err, "dir_creation_failed", "failed to create watch folder")
	}
	if err := os.MkdirAll(s.completedFolder, 0755); err != nil {
		return errors.Wrap(err, "dir_creation_failed", "failed to create completed folder")
	}

	s.logger.Info("Starting folder watcher",
		"watch_folder", s.watchFolder,
		"completed_folder", s.completedFolder,
		"check_interval", s.checkInterval,
	)

	// Cleanup goroutine - removes old entries every hour
	go s.cleanupProcessedFiles(ctx)

	ticker := time.NewTicker(s.checkInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			s.logger.Info("Folder watcher stopping")
			return ctx.Err()
		case <-ticker.C:
			if err := s.processFolder(ctx); err != nil {
				s.logger.Error("Error processing folder", "error", err)
			}
		}
	}
}

// DistributeVideo distributes a video to multiple platforms.
func (s *Service) DistributeVideo(ctx context.Context, job *domain.DistributionJob) error {
	if err := job.Video.Validate(); err != nil {
		return errors.Wrap(err, "invalid_video", "video validation failed")
	}

	fmt.Printf("📊 Starting distribution for: %s\n", job.Video.Title)
	fmt.Printf("📹 File: %s\n", job.Video.FileName())
	fmt.Printf("🚀 Platforms: %v\n", job.Platforms)
	
	s.logger.Info("Starting video distribution",
		"file", job.Video.FileName(),
		"platforms", job.Platforms,
	)

	job.Results = make(map[domain.Platform]domain.DistributionResult)
	job.Status = domain.StatusProcessing

	// Process each platform
	for i, platform := range job.Platforms {
		fmt.Printf("\n[%d/%d] Uploading to %s...\n", i+1, len(job.Platforms), platform)
		
		// Update progress file
		s.updateProgressFile(job.Video.FilePath, platform, "processing")
		
		result := s.distributeToplatform(ctx, job.Video, platform)
		job.Results[platform] = result
		
		if result.Success {
			fmt.Printf("✅ %s upload successful! Video ID: %s\n", platform, result.VideoID)
			s.updateProgressFile(job.Video.FilePath, platform, "completed:"+result.VideoID)
		} else {
			fmt.Printf("❌ %s upload failed: %v\n", platform, result.Error)
			s.updateProgressFile(job.Video.FilePath, platform, "failed:"+fmt.Sprint(result.Error))
		}
	}

	// Update job status
	if job.HasFailures() {
		job.Status = domain.StatusFailed
	} else {
		job.Status = domain.StatusCompleted
	}

	fmt.Printf("\n📊 Distribution Summary: %s\n", job.Summary())
	s.logger.Info("Video distribution completed", "summary", job.Summary())
	return nil
}

// Stop gracefully stops the distributor.
func (s *Service) Stop(ctx context.Context) error {
	s.logger.Info("Distributor service stopped")
	return nil
}

// processFolder scans the watch folder and processes new videos.
func (s *Service) processFolder(ctx context.Context) error {
	entries, err := os.ReadDir(s.watchFolder)
	if err != nil {
		return errors.Wrap(err, "read_dir_failed", "failed to read watch folder")
	}

	for _, entry := range entries {
		if entry.IsDir() {
			// Process user subdirectories (e.g., user_8088600359)
			subDirPath := filepath.Join(s.watchFolder, entry.Name())
			if err := s.processUserFolder(ctx, subDirPath); err != nil {
				s.logger.Error("Failed to process user folder", "folder", entry.Name(), "error", err)
			}
			continue
		}

		filename := entry.Name()
		
		// Skip metadata files
		if strings.HasSuffix(filename, ".json") {
			continue
		}

		// Skip already processed files
		if _, processed := s.processedFiles[filename]; processed {
			continue
		}

		// Check for video extensions
		if !isVideoFile(filename) {
			continue
		}

		// Process the video
		videoPath := filepath.Join(s.watchFolder, filename)
		if err := s.processVideo(ctx, videoPath); err != nil {
			s.logger.Error("Failed to process video",
				"file", filename,
				"error", err,
			)
			s.processedFiles[filename] = ProcessedFile{
				Timestamp: time.Now(),
				Success:   false,
			}
		} else {
			s.processedFiles[filename] = ProcessedFile{
				Timestamp: time.Now(),
				Success:   true,
			}
		}
	}

	return nil
}

// processUserFolder processes videos in a user-specific subfolder.
func (s *Service) processUserFolder(ctx context.Context, folderPath string) error {
	entries, err := os.ReadDir(folderPath)
	if err != nil {
		return errors.Wrap(err, "read_dir_failed", "failed to read user folder")
	}

	for _, entry := range entries {
		if entry.IsDir() {
			continue // Skip nested directories
		}

		filename := entry.Name()
		
		// Skip metadata and progress files
		if strings.HasSuffix(filename, ".json") {
			continue
		}

		// Skip already processed files
		fullPath := filepath.Join(folderPath, filename)
		if _, processed := s.processedFiles[fullPath]; processed {
			continue
		}

		// Check for video extensions
		if !isVideoFile(filename) {
			continue
		}

		// Process the video
		videoPath := filepath.Join(folderPath, filename)
		if err := s.processVideo(ctx, videoPath); err != nil {
			s.logger.Error("Failed to process video",
				"file", filename,
				"error", err,
			)
			s.processedFiles[fullPath] = ProcessedFile{
				Timestamp: time.Now(),
				Success:   false,
			}
		} else {
			s.processedFiles[fullPath] = ProcessedFile{
				Timestamp: time.Now(),
				Success:   true,
			}
		}
	}

	return nil
}

// processVideo processes a single video file.
func (s *Service) processVideo(ctx context.Context, videoPath string) error {
	s.logger.Info("Processing video", "path", videoPath)

	// Look for metadata JSON
	metadataPath := strings.TrimSuffix(videoPath, filepath.Ext(videoPath)) + ".json"
	
	var metadata VideoMetadata
	if _, err := os.Stat(metadataPath); err == nil {
		// Metadata exists, load it
		data, err := os.ReadFile(metadataPath)
		if err != nil {
			return errors.Wrap(err, "metadata_read_failed", "failed to read metadata")
		}
		if err := json.Unmarshal(data, &metadata); err != nil {
			return errors.Wrap(err, "metadata_parse_failed", "failed to parse metadata")
		}
	} else {
		// No metadata, use defaults
		metadata = s.getDefaultMetadata(videoPath)
	}

	// Create video domain model
	video := &domain.Video{
		FilePath:    videoPath,
		Title:       metadata.Title,
		Description: metadata.Description,
		Tags:        metadata.Tags,
		Privacy:     domain.VideoPrivacy(metadata.YouTube.Privacy),
		CategoryID:  metadata.YouTube.CategoryID,
		AccountID:   metadata.YouTube.Account,
	}

	// Determine platforms
	platforms := s.getPlatforms(metadata)

	// Create distribution job
	job := &domain.DistributionJob{
		Video:     video,
		Platforms: platforms,
		Status:    domain.StatusPending,
		Results:   make(map[domain.Platform]domain.DistributionResult),
	}

	// Distribute the video
	if err := s.DistributeVideo(ctx, job); err != nil {
		return err
	}

	// Handle post-upload cleanup
	s.handlePostUpload(videoPath, metadataPath, job.HasFailures())

	return nil
}

// distributeToplatform distributes a video to a specific platform.
func (s *Service) distributeToplatform(ctx context.Context, video *domain.Video, platform domain.Platform) domain.DistributionResult {
	startTime := time.Now()
	result := domain.DistributionResult{
		Platform: platform,
		Success:  false,
	}

	switch platform {
	case domain.PlatformYouTube:
		videoID, err := s.youtubeService.UploadVideo(ctx, video)
		if err != nil {
			result.Error = err
			result.Success = false
		} else {
			result.VideoID = videoID
			result.URL = fmt.Sprintf("https://youtube.com/watch?v=%s", videoID)
			result.Success = true
		}

	case domain.PlatformTikTok:
		// Upload to TikTok using TiktokAutoUploader
		s.logger.Info("Uploading to TikTok", "file", video.FilePath)
		
		publishID, err := s.uploadToTikTok(ctx, video)
		if err != nil {
			s.logger.Error("TikTok upload failed", "error", err, "details", fmt.Sprintf("%v", err))
			fmt.Printf("❌ TikTok upload error: %v\n", err) // Print to stdout for visibility
			result.Error = err
			result.Success = false
		} else {
			s.logger.Info("TikTok upload successful", "publish_id", publishID)
			fmt.Printf("✅ TikTok upload successful: %s\n", publishID)
			result.VideoID = publishID
			result.Success = true
		}

	case domain.PlatformInstagram:
		// Upload to Instagram using instagrapi-rest
		s.logger.Info("Uploading to Instagram", "file", video.FilePath)
		
		mediaID, err := s.uploadToInstagram(ctx, video)
		if err != nil {
			s.logger.Error("Instagram upload failed", "error", err, "details", fmt.Sprintf("%v", err))
			fmt.Printf("❌ Instagram upload error: %v\n", err) // Print to stdout for visibility
			result.Error = err
			result.Success = false
		} else {
			s.logger.Info("Instagram upload successful", "media_id", mediaID)
			fmt.Printf("✅ Instagram upload successful: %s\n", mediaID)
			result.VideoID = mediaID
			result.Success = true
		}

	default:
		result.Error = fmt.Errorf("unsupported platform: %s", platform)
		result.Success = false
	}

	result.Duration = time.Since(startTime).Milliseconds()
	return result
}

// uploadToTikTok uploads a video to TikTok using TiktokAutoUploader.
func (s *Service) uploadToTikTok(ctx context.Context, video *domain.Video) (string, error) {
	// Get absolute paths
	absVideoPath, err := filepath.Abs(video.FilePath)
	if err != nil {
		return "", fmt.Errorf("failed to get absolute video path: %w", err)
	}
	
	// Get absolute path to TikTok uploader directory
	uploaderDir, err := filepath.Abs("TiktokAutoUploader")
	if err != nil {
		return "", fmt.Errorf("failed to get uploader directory: %w", err)
	}
	
	// Check if TiktokAutoUploader exists
	if _, err := os.Stat(uploaderDir); os.IsNotExist(err) {
		return "", fmt.Errorf("TiktokAutoUploader directory not found at: %s", uploaderDir)
	}
	
	// Combine title and description for TikTok caption
	caption := video.Title
	if video.Description != "" {
		caption = video.Title + "\n\n" + video.Description
	}
	
	// Get TikTok username from config
	tiktokUsername := s.config.TikTok.Username
	if tiktokUsername == "" {
		return "", fmt.Errorf("TikTok username not configured in config.json")
	}
	
	// Build command
	pythonPath := filepath.Join(uploaderDir, "venv/bin/python")
	cmd := exec.CommandContext(ctx,
		pythonPath,
		"cli.py",
		"upload",
		"--user", tiktokUsername,
		"-v", absVideoPath,
		"-t", caption,
		"--visibility", "0",  // 0 = public, 1 = private
		"--comment", "1",     // Allow comments
		"--duet", "0",        // Allow duet
		"--stitch", "0",      // Allow stitch
	)
	
	// Set working directory
	cmd.Dir = uploaderDir
	
	// Capture output
	output, err := cmd.CombinedOutput()
	s.logger.Debug("TikTok uploader output", "output", string(output))
	
	if err != nil {
		return "", fmt.Errorf("TikTok upload failed: %w\nOutput: %s", err, string(output))
	}
	
	return "uploaded", nil
}

// uploadToInstagram uploads a video to Instagram using instagrapi-rest API.
func (s *Service) uploadToInstagram(ctx context.Context, video *domain.Video) (string, error) {
	// Get Instagram config
	apiURL := s.config.Instagram.APIBaseURL
	if apiURL == "" {
		apiURL = "http://localhost:8000"
	}
	
	username := s.config.Instagram.Username
	if username == "" {
		return "", fmt.Errorf("instagram username not configured")
	}
	
	// Read existing session (no auto-login)
	sessionID, err := s.getInstagramSession(username)
	if err != nil {
		return "", fmt.Errorf("no Instagram session found. Run: go run cmd/auth/instagram/main.go %s", username)
	}
	
	// Get absolute path
	absVideoPath, err := filepath.Abs(video.FilePath)
	if err != nil {
		return "", fmt.Errorf("failed to get absolute video path: %w", err)
	}
	
	// Combine title and description for caption
	caption := video.Title
	if video.Description != "" {
		caption = video.Title + "\n\n" + video.Description
	}
	
	// Upload video
	mediaID, err := s.uploadVideoToInstagram(ctx, apiURL, sessionID, absVideoPath, caption)
	if err != nil {
		return "", fmt.Errorf("instagram upload failed: %w", err)
	}
	
	return mediaID, nil
}

// getInstagramSession reads existing Instagram session (no auto-login).
func (s *Service) getInstagramSession(username string) (string, error) {
	sessionDir := s.config.Instagram.SessionDir
	if sessionDir == "" {
		sessionDir = "instagram_sessions"
	}
	
	sessionFile := filepath.Join(sessionDir, fmt.Sprintf("session_%s.txt", username))
	
	data, err := os.ReadFile(sessionFile)
	if err != nil {
		return "", fmt.Errorf("session file not found: %s", sessionFile)
	}
	
	sessionID := strings.TrimSpace(string(data))
	if sessionID == "" {
		return "", fmt.Errorf("session file is empty")
	}
	
	s.logger.Debug("Using Instagram session", "username", username)
	return sessionID, nil
}

// uploadVideoToInstagram uploads a video file to Instagram feed.
func (s *Service) uploadVideoToInstagram(ctx context.Context, apiURL, sessionID, videoPath, caption string) (string, error) {
	// Prepare multipart form
	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)
	
	// Add sessionid field
	if err := writer.WriteField("sessionid", sessionID); err != nil {
		return "", fmt.Errorf("failed to write sessionid field: %w", err)
	}
	
	// Add caption field
	if err := writer.WriteField("caption", caption); err != nil {
		return "", fmt.Errorf("failed to write caption field: %w", err)
	}
	
	// Add video file
	file, err := os.Open(videoPath)
	if err != nil {
		return "", fmt.Errorf("failed to open video file: %w", err)
	}
	defer file.Close()
	
	part, err := writer.CreateFormFile("file", filepath.Base(videoPath))
	if err != nil {
		return "", fmt.Errorf("failed to create form file: %w", err)
	}
	
	if _, err := io.Copy(part, file); err != nil {
		return "", fmt.Errorf("failed to copy file content: %w", err)
	}
	
	if err := writer.Close(); err != nil {
		return "", fmt.Errorf("failed to close multipart writer: %w", err)
	}
	
	// Upload to Instagram
	uploadURL := fmt.Sprintf("%s/video/upload", apiURL)
	
	req, err := http.NewRequestWithContext(ctx, "POST", uploadURL, &buf)
	if err != nil {
		return "", fmt.Errorf("failed to create upload request: %w", err)
	}
	
	req.Header.Set("Content-Type", writer.FormDataContentType())
	req.Header.Set("accept", "application/json")
	
	client := &http.Client{Timeout: 300 * time.Second} // 5 minutes for video upload
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("upload request failed: %w", err)
	}
	defer resp.Body.Close()
	
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read upload response: %w", err)
	}
	
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("upload failed with status %d: %s", resp.StatusCode, string(body))
	}
	
	// Parse response to get media ID
	var uploadResp map[string]interface{}
	if err := json.Unmarshal(body, &uploadResp); err != nil {
		return "", fmt.Errorf("failed to parse upload response: %w", err)
	}
	
	// Extract media ID from response
	if mediaData, ok := uploadResp["media"].(map[string]interface{}); ok {
		if mediaID, ok := mediaData["id"].(string); ok {
			return mediaID, nil
		}
	}
	
	// If we can't extract media ID, return success message
	s.logger.Debug("Instagram upload response", "body", string(body))
	return "uploaded", nil
}

// handlePostUpload handles file cleanup after upload.
func (s *Service) handlePostUpload(videoPath, metadataPath string, hasFailed bool) {
	if hasFailed {
		s.logger.Warn("Upload had failures, keeping file", "path", videoPath)
		return
	}

	// Save completion results to completed/ folder
	s.saveCompletionResults(videoPath, metadataPath)

	if s.deleteAfterUpload {
		s.logger.Info("Deleting uploaded file", "path", videoPath)
		os.Remove(videoPath)
		os.Remove(metadataPath)
		// Also remove progress file
		progressPath := strings.TrimSuffix(videoPath, filepath.Ext(videoPath)) + "_progress.json"
		os.Remove(progressPath)
	} else if s.moveToCompleted {
		s.logger.Info("Moving to completed folder", "path", videoPath)
		filename := filepath.Base(videoPath)
		destPath := filepath.Join(s.completedFolder, filename)
		os.Rename(videoPath, destPath)
		
		// Also move metadata if it exists
		if _, err := os.Stat(metadataPath); err == nil {
			metaFilename := filepath.Base(metadataPath)
			destMetaPath := filepath.Join(s.completedFolder, metaFilename)
			os.Rename(metadataPath, destMetaPath)
		}
	}
}

// updateProgressFile updates the progress file for real-time tracking.
func (s *Service) updateProgressFile(videoPath string, platform domain.Platform, status string) {
	progressPath := strings.TrimSuffix(videoPath, filepath.Ext(videoPath)) + "_progress.json"
	
	// Read existing progress
	var progress map[string]interface{}
	if data, err := os.ReadFile(progressPath); err == nil {
		json.Unmarshal(data, &progress)
	} else {
		progress = make(map[string]interface{})
	}
	
	// Update platform status
	if progress["platforms"] == nil {
		progress["platforms"] = make(map[string]interface{})
	}
	platforms := progress["platforms"].(map[string]interface{})
	platforms[string(platform)] = status
	progress["updated_at"] = time.Now().Format(time.RFC3339)
	
	// Write back
	data, _ := json.MarshalIndent(progress, "", "  ")
	os.WriteFile(progressPath, data, 0644)
}

// saveCompletionResults saves upload results to completed/ folder.
func (s *Service) saveCompletionResults(videoPath, metadataPath string) {
	// Read progress file to get results
	progressPath := strings.TrimSuffix(videoPath, filepath.Ext(videoPath)) + "_progress.json"
	progressData, err := os.ReadFile(progressPath)
	if err != nil {
		s.logger.Warn("No progress file to save", "path", progressPath)
		return
	}
	
	// Read metadata
	var metadata VideoMetadata
	if metaData, err := os.ReadFile(metadataPath); err == nil {
		json.Unmarshal(metaData, &metadata)
	}
	
	// Create completion record
	var progress map[string]interface{}
	json.Unmarshal(progressData, &progress)
	
	completionRecord := map[string]interface{}{
		"title":        metadata.Title,
		"description":  metadata.Description,
		"tags":         metadata.Tags,
		"platforms":    progress["platforms"],
		"completed_at": time.Now().Format(time.RFC3339),
		"video_file":   filepath.Base(videoPath),
	}
	
	// Determine if video is in a user subfolder
	videoDir := filepath.Dir(videoPath)
	var completionDir string
	
	// Check if video is in user_XXX subfolder
	if strings.Contains(videoDir, "user_") {
		userFolder := filepath.Base(videoDir)
		completionDir = filepath.Join(s.completedFolder, userFolder)
	} else {
		completionDir = s.completedFolder
	}
	
	// Create completion directory
	os.MkdirAll(completionDir, 0755)
	completionPath := filepath.Join(completionDir, 
		strings.TrimSuffix(filepath.Base(videoPath), filepath.Ext(videoPath)) + "_results.json")
	
	data, _ := json.MarshalIndent(completionRecord, "", "  ")
	if err := os.WriteFile(completionPath, data, 0644); err == nil {
		s.logger.Info("Saved completion results", "path", completionPath)
	}
}

// cleanupProcessedFiles removes old entries from the processed files map.
func (s *Service) cleanupProcessedFiles(ctx context.Context) {
	ticker := time.NewTicker(1 * time.Hour)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			cutoff := time.Now().Add(-24 * time.Hour)
			for key, pf := range s.processedFiles {
				if pf.Timestamp.Before(cutoff) {
					delete(s.processedFiles, key)
					s.logger.Debug("Cleaned up old entry", "file", key)
				}
			}
		}
	}
}

// getDefaultMetadata returns default metadata for a video.
func (s *Service) getDefaultMetadata(videoPath string) VideoMetadata {
	filename := filepath.Base(videoPath)
	title := strings.TrimSuffix(filename, filepath.Ext(filename))

	// Use first account as default
	var defaultAccount string
	if len(s.config.YouTube.Accounts) > 0 {
		defaultAccount = s.config.YouTube.Accounts[0].Email
	}

	metadata := VideoMetadata{
		Title:       title,
		Description: "Uploaded via YouTube Distributor",
		Tags:        []string{"automated"},
		Platforms:   []string{"youtube"},
	}
	metadata.YouTube.Privacy = "private"
	metadata.YouTube.Account = defaultAccount
	metadata.YouTube.CategoryID = "22" // People & Blogs

	return metadata
}

// getPlatforms extracts platforms from metadata.
func (s *Service) getPlatforms(metadata VideoMetadata) []domain.Platform {
	var platforms []domain.Platform
	
	for _, p := range metadata.Platforms {
		platform := domain.Platform(strings.ToLower(p))
		if platform.IsValid() {
			platforms = append(platforms, platform)
		}
	}

	// Default to YouTube if no platforms specified
	if len(platforms) == 0 {
		platforms = []domain.Platform{domain.PlatformYouTube}
	}

	return platforms
}

// isVideoFile checks if a file is a video based on extension.
func isVideoFile(filename string) bool {
	ext := strings.ToLower(filepath.Ext(filename))
	videoExts := []string{".mp4", ".avi", ".mov", ".mkv", ".flv", ".wmv", ".webm"}
	
	for _, videoExt := range videoExts {
		if ext == videoExt {
			return true
		}
	}
	return false
}

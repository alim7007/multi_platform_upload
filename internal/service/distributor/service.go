package distributor

import (
	"context"
	"encoding/json"
	"fmt"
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
		result := s.distributeToplatform(ctx, job.Video, platform)
		job.Results[platform] = result
		
		if result.Success {
			fmt.Printf("✅ %s upload successful! Video ID: %s\n", platform, result.VideoID)
		} else {
			fmt.Printf("❌ %s upload failed: %v\n", platform, result.Error)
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

// handlePostUpload handles file cleanup after upload.
func (s *Service) handlePostUpload(videoPath, metadataPath string, hasFailed bool) {
	if hasFailed {
		s.logger.Warn("Upload had failures, keeping file", "path", videoPath)
		return
	}

	if s.deleteAfterUpload {
		s.logger.Info("Deleting uploaded file", "path", videoPath)
		os.Remove(videoPath)
		os.Remove(metadataPath)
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

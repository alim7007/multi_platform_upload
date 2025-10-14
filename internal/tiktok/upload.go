package tiktok

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

// VideoMetadata represents TikTok video metadata
type VideoMetadata struct {
	Title           string
	Description     string
	PrivacyLevel    string // "PUBLIC_TO_EVERYONE", "MUTUAL_FOLLOW_FRIENDS", "SELF_ONLY"
	DisableComment  bool
	DisableDuet     bool
	DisableStitch   bool
	VideoCoverTime  int // Timestamp for cover (in milliseconds)
}

// InitUploadRequest represents the upload initialization request
type InitUploadRequest struct {
	PostInfo struct {
		Title          string `json:"title"`
		Description    string `json:"description,omitempty"`
		PrivacyLevel   string `json:"privacy_level"`
		DisableComment bool   `json:"disable_comment"`
		DisableDuet    bool   `json:"disable_duet"`
		DisableStitch  bool   `json:"disable_stitch"`
	} `json:"post_info"`
	SourceInfo struct {
		Source      string `json:"source"`
		VideoSize   int64  `json:"video_size"`
		ChunkSize   int    `json:"chunk_size"`
		TotalChunks int    `json:"total_chunk_count"`
	} `json:"source_info"`
}

// InitUploadResponse represents the upload initialization response
type InitUploadResponse struct {
	Data struct {
		PublishID string `json:"publish_id"`
		UploadURL string `json:"upload_url"`
	} `json:"data"`
	Error struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

// PublishStatusResponse represents the publish status response
type PublishStatusResponse struct {
	Data struct {
		Status     string `json:"status"` // "PROCESSING_UPLOAD", "SEND_TO_USER_INBOX", "PUBLISH_COMPLETE"
		PublishID  string `json:"publish_id"`
		FailReason string `json:"fail_reason,omitempty"`
	} `json:"data"`
	Error struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

// UploadVideo uploads a video to TikTok (Sandbox or Production)
func (c *Client) UploadVideo(videoPath string, metadata VideoMetadata) (string, error) {
	// Validate file exists and check size
	fileInfo, err := os.Stat(videoPath)
	if err != nil {
		return "", fmt.Errorf("failed to stat video file: %w", err)
	}
	
	// TikTok has a 4GB limit for chunked upload, 50MB for direct upload
	maxSize := int64(50 * 1024 * 1024) // 50MB
	if fileInfo.Size() > maxSize {
		return "", fmt.Errorf("video file too large: %d MB (max 50MB for direct upload)", fileInfo.Size()/1024/1024)
	}

	// Default values
	if metadata.Title == "" {
		metadata.Title = "Uploaded via API"
	}
	if metadata.PrivacyLevel == "" {
		metadata.PrivacyLevel = "SELF_ONLY" // Safe default for Sandbox
	}

	fmt.Printf("📊 Video size: %.2f MB\n", float64(fileInfo.Size())/1024/1024)

	// Step 1: Initialize upload
	fmt.Println("⏳ Step 1/3: Initializing upload...")
	publishID, uploadURL, err := c.initializeUpload(metadata, fileInfo.Size())
	if err != nil {
		return "", fmt.Errorf("init failed: %w", err)
	}
	fmt.Printf("✅ Initialized (Publish ID: %s)\n", publishID)

	// Step 2: Upload video file
	fmt.Println("\n⏳ Step 2/3: Uploading video...")
	if err := c.uploadVideoFile(uploadURL, videoPath); err != nil {
		return "", fmt.Errorf("upload failed: %w", err)
	}
	fmt.Println("✅ Upload complete")

	// Step 3: Wait for processing
	fmt.Println("\n⏳ Step 3/3: Processing...")
	if err := c.waitForProcessing(publishID); err != nil {
		return "", fmt.Errorf("processing failed: %w", err)
	}
	fmt.Println("✅ Video published")

	return publishID, nil
}

// initializeUpload initializes the upload session
func (c *Client) initializeUpload(metadata VideoMetadata, fileSize int64) (string, string, error) {
	// Prepare request
	req := InitUploadRequest{}
	req.PostInfo.Title = metadata.Title
	req.PostInfo.Description = metadata.Description
	req.PostInfo.PrivacyLevel = metadata.PrivacyLevel
	req.PostInfo.DisableComment = metadata.DisableComment
	req.PostInfo.DisableDuet = metadata.DisableDuet
	req.PostInfo.DisableStitch = metadata.DisableStitch

	req.SourceInfo.Source = "FILE_UPLOAD"
	req.SourceInfo.VideoSize = fileSize
	
	// TikTok requires chunk_size between 5MB-64MB
	// For files < 64MB, use the file size as chunk size (single chunk)
	chunkSize := int64(10 * 1024 * 1024) // Default 10MB
	if fileSize < 64*1024*1024 {
		chunkSize = fileSize // Single chunk for small files
	}
	
	req.SourceInfo.ChunkSize = int(chunkSize)
	req.SourceInfo.TotalChunks = 1 // Always 1 chunk for files under 64MB

	// Marshal request
	body, err := json.Marshal(req)
	if err != nil {
		return "", "", err
	}

	// Make API call
	httpReq, err := http.NewRequest("POST", "https://open.tiktokapis.com/v2/post/publish/video/init/", bytes.NewReader(body))
	if err != nil {
		return "", "", err
	}

	httpReq.Header.Set("Authorization", "Bearer "+c.Token.AccessToken)
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := c.HTTPClient.Do(httpReq)
	if err != nil {
		return "", "", err
	}
	defer resp.Body.Close()

	// Parse response
	var result InitUploadResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", "", err
	}

	if result.Error.Code != "" && result.Error.Code != "ok" {
		return "", "", fmt.Errorf("TikTok error: %s", result.Error.Message)
	}

	return result.Data.PublishID, result.Data.UploadURL, nil
}

// uploadVideoFile uploads the actual video file
func (c *Client) uploadVideoFile(uploadURL, videoPath string) error {
	file, err := os.Open(videoPath)
	if err != nil {
		return err
	}
	defer file.Close()

	fileInfo, _ := file.Stat()
	totalSize := fileInfo.Size()

	// Create progress reader
	progressReader := &progressReader{
		reader:    file,
		total:     totalSize,
		onProgress: func(current, total int64) {
			percent := float64(current) / float64(total) * 100
			fmt.Printf("\r   Progress: %.1f%% (%d/%d MB)", 
				percent,
				current/1024/1024,
				total/1024/1024)
		},
	}

	// Upload
	req, err := http.NewRequest("PUT", uploadURL, progressReader)
	if err != nil {
		return err
	}

	req.Header.Set("Content-Type", "video/mp4")
	req.ContentLength = totalSize

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	fmt.Println() // New line after progress

	if resp.StatusCode != 200 && resp.StatusCode != 201 {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("upload failed (status %d): %s", resp.StatusCode, string(body))
	}

	return nil
}

// waitForProcessing waits for video processing to complete
func (c *Client) waitForProcessing(publishID string) error {
	maxAttempts := 60 // 5 minutes max (5 second intervals)
	
	for i := 0; i < maxAttempts; i++ {
		status, err := c.getPublishStatus(publishID)
		if err != nil {
			return err
		}

		switch status {
		case "PUBLISH_COMPLETE":
			return nil
		case "FAILED":
			return fmt.Errorf("publish failed")
		case "PROCESSING_UPLOAD", "SEND_TO_USER_INBOX":
			fmt.Printf("\r   Status: %s... (%d/%d)", status, i+1, maxAttempts)
			time.Sleep(5 * time.Second)
		default:
			fmt.Printf("\r   Status: %s... (%d/%d)", status, i+1, maxAttempts)
			time.Sleep(5 * time.Second)
		}
	}

	return fmt.Errorf("timeout waiting for processing")
}

// getPublishStatus checks the status of a publish
func (c *Client) getPublishStatus(publishID string) (string, error) {
	url := fmt.Sprintf("https://open.tiktokapis.com/v2/post/publish/status/%s/", publishID)
	
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return "", err
	}

	req.Header.Set("Authorization", "Bearer "+c.Token.AccessToken)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	var result PublishStatusResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", err
	}

	if result.Error.Code != "" && result.Error.Code != "ok" {
		return "", fmt.Errorf("TikTok error: %s", result.Error.Message)
	}

	return result.Data.Status, nil
}

// progressReader wraps io.Reader to track progress
type progressReader struct {
	reader     io.Reader
	total      int64
	read       int64
	onProgress func(current, total int64)
}

func (pr *progressReader) Read(p []byte) (int, error) {
	n, err := pr.reader.Read(p)
	pr.read += int64(n)
	if pr.onProgress != nil {
		pr.onProgress(pr.read, pr.total)
	}
	return n, err
}
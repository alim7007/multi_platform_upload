package youtube

import (
	"fmt"
	"os"

	"google.golang.org/api/youtube/v3"
)

// VideoMetadata contains metadata for video upload
type VideoMetadata struct {
	Title              string
	Description        string
	Tags               []string
	CategoryID         string // Default: "22" (People & Blogs)
	Privacy            string // "public", "private", "unlisted"
	MadeForKids        *bool   // Set true if video is for kids
}

// UploadVideo uploads a video to YouTube
func (c *Client) UploadVideo(videoPath string, metadata VideoMetadata) (string, error) {
	// Open video file
	file, err := os.Open(videoPath)
	if err != nil {
		return "", fmt.Errorf("failed to open video: %w", err)
	}
	defer file.Close()

	// Default values
	if metadata.CategoryID == "" {
		metadata.CategoryID = "22" // People & Blogs
	}
	if metadata.Privacy == "" {
		metadata.Privacy = "private"
	}

	// Default MadeForKids to false if not specified
	madeForKids := false
	if metadata.MadeForKids != nil {
		madeForKids = *metadata.MadeForKids
	}

	// Create video object
	video := &youtube.Video{
		Snippet: &youtube.VideoSnippet{
			Title:       metadata.Title,
			Description: metadata.Description,
			CategoryId:  metadata.CategoryID,
		},
		Status: &youtube.VideoStatus{
			PrivacyStatus:           metadata.Privacy,
			SelfDeclaredMadeForKids: madeForKids,
		},
	}

	if len(metadata.Tags) > 0 {
		video.Snippet.Tags = metadata.Tags
	}

	// Create upload call
	call := c.Service.Videos.Insert([]string{"snippet", "status"}, video)

	// Set media upload (auto-detects content type)
	call = call.Media(file)

	// Progress tracking
	call.ProgressUpdater(func(current, total int64) {
		percent := float64(current) / float64(total) * 100
		fmt.Printf("\r   Uploading: %.1f%% (%d/%d MB)", 
			percent, 
			current/1024/1024, 
			total/1024/1024)
	})

	// Execute upload
	response, err := call.Do()
	if err != nil {
		return "", fmt.Errorf("upload failed: %w", err)
	}

	fmt.Println() // New line after progress

	return response.Id, nil
}

// GetVideoURL returns the YouTube URL for a video ID
func GetVideoURL(videoID string) string {
	return fmt.Sprintf("https://www.youtube.com/watch?v=%s", videoID)
}
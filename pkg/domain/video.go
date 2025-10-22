package domain

import (
	"fmt"
	"path/filepath"
	"strings"
)

// VideoPrivacy represents the privacy setting for a video.
type VideoPrivacy string

const (
	PrivacyPublic   VideoPrivacy = "public"
	PrivacyPrivate  VideoPrivacy = "private"
	PrivacyUnlisted VideoPrivacy = "unlisted"
)

// Video represents a video to be uploaded/distributed.
type Video struct {
	FilePath    string       // Path to the video file
	Title       string       // Video title
	Description string       // Video description
	Tags        []string     // Video tags
	Privacy     VideoPrivacy // Privacy setting
	CategoryID  string       // YouTube category ID
	AccountID   string       // Account to upload with
}

// Validate checks if the video has all required fields.
func (v *Video) Validate() error {
	if v.FilePath == "" {
		return ErrInvalidVideo("file_path is required")
	}
	if v.Title == "" {
		return ErrInvalidVideo("title is required")
	}
	if v.AccountID == "" {
		return ErrInvalidVideo("account_id is required")
	}
	if !v.Privacy.IsValid() {
		return ErrInvalidVideo("invalid privacy setting")
	}
	return nil
}

// FileName returns the base name of the video file.
func (v *Video) FileName() string {
	return filepath.Base(v.FilePath)
}

// IsValid checks if the privacy setting is valid.
func (p VideoPrivacy) IsValid() bool {
	switch p {
	case PrivacyPublic, PrivacyPrivate, PrivacyUnlisted:
		return true
	default:
		return false
	}
}

// String returns the string representation of the privacy setting.
func (p VideoPrivacy) String() string {
	return string(p)
}

// ErrInvalidVideo creates a validation error for a video.
func ErrInvalidVideo(msg string) error {
	return fmt.Errorf("invalid video: %s", msg)
}

// Platform represents a distribution platform.
type Platform string

const (
	PlatformYouTube   Platform = "youtube"
	PlatformTikTok    Platform = "tiktok"
	PlatformInstagram Platform = "instagram"
)

// IsValid checks if the platform is supported.
func (p Platform) IsValid() bool {
	switch p {
	case PlatformYouTube, PlatformTikTok, PlatformInstagram:
		return true
	default:
		return false
	}
}

// String returns the string representation of the platform.
func (p Platform) String() string {
	return string(p)
}

// DistributionJob represents a video distribution job.
type DistributionJob struct {
	Video     *Video
	Platforms []Platform
	Status    JobStatus
	Results   map[Platform]DistributionResult
}

// JobStatus represents the status of a distribution job.
type JobStatus string

const (
	StatusPending    JobStatus = "pending"
	StatusProcessing JobStatus = "processing"
	StatusCompleted  JobStatus = "completed"
	StatusFailed     JobStatus = "failed"
)

// DistributionResult represents the result of uploading to a platform.
type DistributionResult struct {
	Platform  Platform
	Success   bool
	VideoID   string // Platform-specific video ID
	URL       string // Direct URL to the video
	Error     error
	Duration  int64 // Upload duration in milliseconds
}

// IsComplete checks if all platforms have been processed.
func (j *DistributionJob) IsComplete() bool {
	return len(j.Results) == len(j.Platforms)
}

// HasFailures checks if any platform upload failed.
func (j *DistributionJob) HasFailures() bool {
	for _, result := range j.Results {
		if !result.Success {
			return true
		}
	}
	return false
}

// SuccessfulPlatforms returns the list of platforms that succeeded.
func (j *DistributionJob) SuccessfulPlatforms() []Platform {
	var platforms []Platform
	for _, result := range j.Results {
		if result.Success {
			platforms = append(platforms, result.Platform)
		}
	}
	return platforms
}

// FailedPlatforms returns the list of platforms that failed.
func (j *DistributionJob) FailedPlatforms() []Platform {
	var platforms []Platform
	for _, result := range j.Results {
		if !result.Success {
			platforms = append(platforms, result.Platform)
		}
	}
	return platforms
}

// Summary returns a human-readable summary of the job.
func (j *DistributionJob) Summary() string {
	var parts []string
	
	successful := j.SuccessfulPlatforms()
	if len(successful) > 0 {
		parts = append(parts, fmt.Sprintf("✅ Succeeded: %v", successful))
	}
	
	failed := j.FailedPlatforms()
	if len(failed) > 0 {
		parts = append(parts, fmt.Sprintf("❌ Failed: %v", failed))
	}
	
	return strings.Join(parts, " | ")
}

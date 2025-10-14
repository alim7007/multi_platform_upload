package distributor

import (
	"encoding/json"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Watcher monitors folder for new videos
type Watcher struct {
	config    *Config
	uploader  *Uploader
	processed map[string]bool // Track processed files
	stop      chan bool
}

// NewWatcher creates a new folder watcher
func NewWatcher(cfg *Config) (*Watcher, error) {
	// Create folders if they don't exist
	os.MkdirAll(cfg.Watcher.Folder, 0755)
	if cfg.Watcher.MoveToCompleted {
		os.MkdirAll(cfg.Watcher.CompletedFolder, 0755)
	}

	// Create uploader
	uploader, err := NewUploader(cfg)
	if err != nil {
		return nil, err
	}

	return &Watcher{
		config:    cfg,
		uploader:  uploader,
		processed: make(map[string]bool),
		stop:      make(chan bool),
	}, nil
}

// Start starts watching the folder
func (w *Watcher) Start() error {
	ticker := time.NewTicker(time.Duration(w.config.Watcher.CheckIntervalSeconds) * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			w.checkForNewVideos()
		case <-w.stop:
			return nil
		}
	}
}

// Stop stops the watcher
func (w *Watcher) Stop() {
	w.stop <- true
}

// checkForNewVideos scans folder for new video+json pairs
func (w *Watcher) checkForNewVideos() {
	files, err := os.ReadDir(w.config.Watcher.Folder)
	if err != nil {
		log.Printf("⚠️  Error reading folder: %v", err)
		return
	}

	// Find video files
	for _, file := range files {
		if file.IsDir() {
			continue
		}

		name := file.Name()
		ext := strings.ToLower(filepath.Ext(name))

		// Only process video files
		if ext != ".mp4" && ext != ".mov" && ext != ".avi" {
			continue
		}

		// Check if already processed
		if w.processed[name] {
			continue
		}

		// Check if JSON config exists
		baseName := strings.TrimSuffix(name, ext)
		jsonPath := filepath.Join(w.config.Watcher.Folder, baseName+".json")

		if _, err := os.Stat(jsonPath); os.IsNotExist(err) {
			log.Printf("⚠️  Skipping %s: no matching .json file", name)
			continue
		}

		// Process this video
		w.processVideo(name, jsonPath)
		w.processed[name] = true
	}
}

// processVideo uploads a video to all platforms
func (w *Watcher) processVideo(videoFile, jsonPath string) {
	log.Println("\n" + strings.Repeat("━", 50))
	log.Printf("🔍 New video detected: %s", videoFile)
	log.Println(strings.Repeat("━", 50))

	videoPath := filepath.Join(w.config.Watcher.Folder, videoFile)

	// Load video config
	videoCfg, err := LoadVideoConfig(jsonPath)
	if err != nil {
		log.Printf("❌ Failed to load config: %v", err)
		return
	}

	// Upload to all platforms
	results := w.uploader.UploadToAll(videoPath, videoCfg)

	// Save results
	w.saveResults(videoFile, results)

	// Handle completed files
	if w.config.Watcher.MoveToCompleted {
		w.moveToCompleted(videoFile, jsonPath)
	} else if w.config.Watcher.DeleteAfterUpload {
		os.Remove(videoPath)
		os.Remove(jsonPath)
		log.Printf("🗑️  Deleted source files")
	}

	log.Println(strings.Repeat("━", 50))
	log.Println("✅ Processing complete!")
	log.Println("")
}

// saveResults saves upload results to JSON
func (w *Watcher) saveResults(videoFile string, results *UploadResults) {
	baseName := strings.TrimSuffix(videoFile, filepath.Ext(videoFile))
	resultsPath := filepath.Join(w.config.Watcher.CompletedFolder, baseName+"_results.json")

	data, err := json.MarshalIndent(results, "", "  ")
	if err != nil {
		log.Printf("⚠️  Failed to save results: %v", err)
		return
	}

	os.WriteFile(resultsPath, data, 0644)
	log.Printf("💾 Results saved: %s", resultsPath)
}

// moveToCompleted moves files to completed folder
func (w *Watcher) moveToCompleted(videoFile, jsonPath string) {
	videoSrc := filepath.Join(w.config.Watcher.Folder, videoFile)
	videoDst := filepath.Join(w.config.Watcher.CompletedFolder, videoFile)

	jsonDst := filepath.Join(w.config.Watcher.CompletedFolder, filepath.Base(jsonPath))

	os.Rename(videoSrc, videoDst)
	os.Rename(jsonPath, jsonDst)

	log.Printf("📁 Moved to completed/")
}
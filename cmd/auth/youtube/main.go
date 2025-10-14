package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"

	"github.com/alim7007/youtube_project/internal/browser"
	"github.com/alim7007/youtube_project/internal/youtube"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
	ytapi "google.golang.org/api/youtube/v3"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("❌ Usage: go run cmd/auth/main.go <account_email>")
		fmt.Println("Example: go run cmd/auth/main.go user@gmail.com")
		os.Exit(1)
	}

	accountEmail := os.Args[1]
	credentialsFile := "credentials.json"
	tokensDir := "tokens"
	tokenFile := filepath.Join(tokensDir, fmt.Sprintf("token_%s.json", accountEmail))

	fmt.Printf("\n🔐 Authenticating account: %s\n", accountEmail)
	fmt.Printf("📝 Token will be saved as: %s\n\n", tokenFile)

	// Create tokens directory if it doesn't exist
	if err := os.MkdirAll(tokensDir, 0755); err != nil {
		log.Fatalf("❌ Failed to create tokens directory: %v", err)
	}

	// Read credentials
	credData, err := os.ReadFile(credentialsFile)
	if err != nil {
		log.Fatalf("❌ Unable to read credentials.json: %v", err)
	}

	// Configure OAuth
	config, err := google.ConfigFromJSON(credData, ytapi.YoutubeForceSslScope)
	if err != nil {
		log.Fatalf("❌ Unable to parse credentials.json: %v", err)
	}
	config.RedirectURL = "http://localhost:8080"

	// Get token
	token := getTokenFromWeb(config)
	saveToken(tokenFile, token)

	// Test authentication
	client, err := youtube.NewClient(credentialsFile, tokenFile, accountEmail)
	if err != nil {
		log.Fatalf("❌ Failed to create YouTube client: %v", err)
	}

	channel, err := client.GetChannelInfo()
	if err != nil {
		log.Fatalf("❌ Failed to get channel info: %v", err)
	}

	fmt.Printf("\n✅ Successfully authenticated!\n")
	fmt.Printf("📺 Channel: %s\n", channel.Snippet.Title)
	fmt.Printf("🎯 Token saved: %s\n\n", tokenFile)
}

func getTokenFromWeb(config *oauth2.Config) *oauth2.Token {
	authURL := config.AuthCodeURL("state-token", oauth2.AccessTypeOffline)
	fmt.Printf("🌐 Opening browser for authentication...\n")
	fmt.Printf("If browser doesn't open, go to this URL:\n%v\n\n", authURL)

	if err := browser.Open(authURL); err != nil {
		fmt.Printf("⚠️  Could not open browser: %v\n", err)
	}

	codeChan := make(chan string)
	server := &http.Server{Addr: ":8080"}

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		code := r.URL.Query().Get("code")
		if code != "" {
			fmt.Fprintf(w, "✅ Success! You can close this window and return to terminal.")
			codeChan <- code
		} else {
			fmt.Fprintf(w, "❌ Error: No authorization code received")
		}
	})

	go func() {
		if err := server.ListenAndServe(); err != http.ErrServerClosed {
			log.Printf("Server error: %v", err)
		}
	}()

	authCode := <-codeChan
	server.Shutdown(context.Background())

	token, err := config.Exchange(context.Background(), authCode)
	if err != nil {
		log.Fatalf("Unable to retrieve token: %v", err)
	}

	return token
}

func saveToken(path string, token *oauth2.Token) {
	fmt.Printf("💾 Saving token to: %s\n", path)
	data, err := json.MarshalIndent(token, "", "  ")
	if err != nil {
		log.Fatalf("Failed to encode token: %v", err)
	}

	if err := os.WriteFile(path, data, 0600); err != nil {
		log.Fatalf("Failed to save token: %v", err)
	}
}
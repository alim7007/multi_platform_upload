package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/alim7007/youtube_project/internal/browser"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
	"google.golang.org/api/option"
	ytapi "google.golang.org/api/youtube/v3"
)

const (
	appName    = "YouTube Account Authenticator"
	appVersion = "2.0.0"
)

type options struct {
	accountEmail    string
	credentialsFile string
	tokensDir       string
}

func main() {
	// Display banner
	displayBanner()

	// Parse flags
	opts := parseFlags()

	// Create tokens directory
	if err := os.MkdirAll(opts.tokensDir, 0755); err != nil {
		log.Fatalf("❌ Failed to create tokens directory: %v", err)
	}

	tokenFile := filepath.Join(opts.tokensDir, fmt.Sprintf("token_%s.json", opts.accountEmail))

	fmt.Printf("🔐 Authenticating account: %s\n", opts.accountEmail)
	fmt.Printf("📝 Token will be saved to: %s\n\n", tokenFile)

	// Read credentials
	credData, err := os.ReadFile(opts.credentialsFile)
	if err != nil {
		log.Fatalf("❌ Unable to read %s: %v\n\nMake sure you have:\n"+
			"1. Created a Google Cloud project\n"+
			"2. Enabled YouTube Data API v3\n"+
			"3. Downloaded OAuth 2.0 credentials as %s",
			opts.credentialsFile, err, opts.credentialsFile)
	}

	// Configure OAuth
	config, err := google.ConfigFromJSON(credData, ytapi.YoutubeForceSslScope)
	if err != nil {
		log.Fatalf("❌ Unable to parse %s: %v", opts.credentialsFile, err)
	}

	// Get token from web
	token := getTokenFromWeb(config)

	// Save token
	if err := saveToken(tokenFile, token); err != nil {
		log.Fatalf("❌ Failed to save token: %v", err)
	}

	fmt.Printf("✅ Token saved successfully to: %s\n\n", tokenFile)

	// Verify authentication by getting channel info
	if err := verifyAuthentication(opts.credentialsFile, tokenFile, opts.accountEmail); err != nil {
		log.Printf("⚠️  Warning: Could not verify authentication: %v", err)
	} else {
		fmt.Println("🎉 Authentication successful!")
	}
}

func parseFlags() *options {
	opts := &options{}

	flag.StringVar(&opts.credentialsFile, "credentials", "credentials.json", "Path to OAuth credentials file")
	flag.StringVar(&opts.tokensDir, "tokens-dir", "tokens/youtube", "Directory to store tokens")

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "%s v%s\n\n", appName, appVersion)
		fmt.Fprintf(os.Stderr, "Usage: %s [options] <ACCOUNT_EMAIL>\n\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Options:\n")
		flag.PrintDefaults()
		fmt.Fprintf(os.Stderr, "\nExamples:\n")
		fmt.Fprintf(os.Stderr, "  %s user@gmail.com\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  %s -tokens-dir tokens/youtube user@gmail.com\n", os.Args[0])
	}

	flag.Parse()

	// Get account email
	if len(flag.Args()) < 1 {
		flag.Usage()
		os.Exit(1)
	}
	opts.accountEmail = flag.Args()[0]

	return opts
}

func getTokenFromWeb(config *oauth2.Config) *oauth2.Token {
	authURL := config.AuthCodeURL("state-token", oauth2.AccessTypeOffline)

	fmt.Println("🌐 Opening browser for authentication...")
	fmt.Println("   If browser doesn't open, visit this URL:")
	fmt.Printf("   %s\n\n", authURL)

	// Try to open browser
	if err := browser.Open(authURL); err != nil {
		fmt.Printf("⚠️  Could not open browser automatically: %v\n", err)
	}

	// Start local server to receive callback
	codeChan := make(chan string)
	server := &http.Server{Addr: ":8080"}

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		code := r.URL.Query().Get("code")
		if code != "" {
			fmt.Fprintf(w, `
				<html>
				<body style="font-family: Arial; text-align: center; padding: 50px;">
					<h1 style="color: green;">✅ Authentication Successful!</h1>
					<p>You can close this window and return to the terminal.</p>
				</body>
				</html>
			`)
			codeChan <- code
		} else {
			fmt.Fprintf(w, `
				<html>
				<body style="font-family: Arial; text-align: center; padding: 50px;">
					<h1 style="color: red;">❌ Authentication Failed</h1>
					<p>No authorization code received.</p>
				</body>
				</html>
			`)
		}
	})

	go server.ListenAndServe()
	defer server.Shutdown(context.Background())

	fmt.Println("⏳ Waiting for authentication...")
	fmt.Println("   📋 If browser shows 'can't be reached', paste the full URL here:")
	
	// Wait for either callback or manual input
	select {
	case code := <-codeChan:
		token, err := config.Exchange(context.Background(), code)
		if err != nil {
			log.Fatalf("❌ Unable to retrieve token from web: %v", err)
		}
		return token
	case <-time.After(30 * time.Second):
		// Fallback to manual entry
		fmt.Println("\n⏱️  No automatic callback received.")
		fmt.Print("📋 Paste the full redirect URL (http://localhost/...) or just the code: ")
		
		var input string
		fmt.Scanln(&input)
		
		// Extract code from URL if full URL was pasted
		code := input
		if strings.Contains(input, "code=") {
			parts := strings.Split(input, "code=")
			if len(parts) > 1 {
				code = strings.Split(parts[1], "&")[0]
			}
		}
		
		token, err := config.Exchange(context.Background(), code)
		if err != nil {
			log.Fatalf("❌ Unable to retrieve token: %v", err)
		}
		return token
	}
}

func saveToken(path string, token *oauth2.Token) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()

	return json.NewEncoder(f).Encode(token)
}

func verifyAuthentication(credentialsFile, tokenFile, accountEmail string) error {
	// Read credentials
	credData, err := os.ReadFile(credentialsFile)
	if err != nil {
		return err
	}

	config, err := google.ConfigFromJSON(credData, ytapi.YoutubeForceSslScope)
	if err != nil {
		return err
	}

	// Read token
	tokenData, err := os.ReadFile(tokenFile)
	if err != nil {
		return err
	}

	var token oauth2.Token
	if err := json.Unmarshal(tokenData, &token); err != nil {
		return err
	}

	// Create HTTP client
	ctx := context.Background()
	httpClient := config.Client(ctx, &token)

	// Create YouTube service
	service, err := ytapi.NewService(ctx, option.WithHTTPClient(httpClient))
	if err != nil {
		return err
	}

	// Get channel info
	call := service.Channels.List([]string{"snippet"}).Mine(true)
	response, err := call.Do()
	if err != nil {
		return err
	}

	if len(response.Items) == 0 {
		return fmt.Errorf("no channel found for this account")
	}

	channel := response.Items[0]
	fmt.Println(strings.Repeat("─", 70))
	fmt.Println("📺 Channel Information:")
	fmt.Printf("   • Name: %s\n", channel.Snippet.Title)
	fmt.Printf("   • Channel ID: %s\n", channel.Id)
	if channel.Snippet.CustomUrl != "" {
		fmt.Printf("   • Handle: @%s\n", channel.Snippet.CustomUrl)
	}
	fmt.Println(strings.Repeat("─", 70))

	return nil
}

func displayBanner() {
	fmt.Println("═══════════════════════════════════════════════════════════════")
	fmt.Printf("  %s v%s\n", appName, appVersion)
	fmt.Println("═══════════════════════════════════════════════════════════════")
	fmt.Println()
}

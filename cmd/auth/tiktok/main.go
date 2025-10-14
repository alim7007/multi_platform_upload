package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/alim7007/youtube_project/internal/browser"
	"github.com/alim7007/youtube_project/internal/tiktok"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("❌ Usage: go run cmd/auth/tiktok/main.go <account_identifier>")
		os.Exit(1)
	}

	accountID := os.Args[1]
	configFile := "config.json"
	tokensDir := "tokens/tiktok"
	tokenFile := filepath.Join(tokensDir, fmt.Sprintf("token_%s.json", accountID))

	fmt.Printf("\n🎵 TikTok Authentication\n")
	fmt.Println(strings.Repeat("=", 80))

	if err := os.MkdirAll(tokensDir, 0755); err != nil {
		log.Fatalf("❌ Failed to create tokens directory: %v", err)
	}

	configData, err := os.ReadFile(configFile)
	if err != nil {
		log.Fatalf("❌ Unable to read config.json: %v", err)
	}

	fmt.Printf("\n📋 Config file content (tiktok section):\n")
	lines := strings.Split(string(configData), "\n")
	inTiktok := false
	for _, line := range lines {
		if strings.Contains(line, `"tiktok"`) {
			inTiktok = true
		}
		if inTiktok {
			fmt.Println(line)
			if strings.Contains(line, "}") && !strings.Contains(line, `"scopes"`) {
				break
			}
		}
	}
	fmt.Println(strings.Repeat("=", 80))

	cfg, err := tiktok.ConfigFromJSON(configData)
	if err != nil {
		log.Fatalf("❌ Unable to parse TikTok config: %v", err)
	}

	fmt.Printf("\n✅ Parsed configuration:\n")
	fmt.Printf("   Client Key: %s\n", cfg.ClientKey)
	fmt.Printf("   Client Secret: %s (length: %d)\n", maskSecret(cfg.ClientSecret), len(cfg.ClientSecret))
	fmt.Printf("   Redirect URL: %s\n", cfg.RedirectURL)
	fmt.Printf("   Scopes: %v\n", cfg.Scopes)
	fmt.Println(strings.Repeat("=", 80))

	codeVerifier := tiktok.GenerateCodeVerifier()
	codeChallenge := tiktok.GenerateCodeChallenge(codeVerifier)

	authURL := cfg.GetAuthCodeURL("state-token", codeChallenge)

	fmt.Printf("\n🔗 Auth URL:\n%s\n", authURL)
	fmt.Println(strings.Repeat("=", 80))

	fmt.Printf("\n🌐 Opening browser for TikTok login...\n")
	fmt.Printf("   If you see 'client_key' error in browser, the key is wrong.\n")
	fmt.Printf("   If you see TikTok login page, the key is CORRECT!\n\n")

	if err := browser.Open(authURL); err != nil {
		fmt.Printf("⚠️  Could not open browser: %v\n", err)
		fmt.Printf("\nManually open this URL:\n%s\n", authURL)
	}

	codeChan := make(chan string)
	errorChan := make(chan string)
	server := &http.Server{Addr: ":8080"}

	http.HandleFunc("/callback", func(w http.ResponseWriter, r *http.Request) {
		fmt.Printf("\n📨 Callback received from TikTok!\n")
		fmt.Printf("   Full URL: %s\n", r.URL.String())

		code := r.URL.Query().Get("code")
		errorCode := r.URL.Query().Get("error")
		errorDesc := r.URL.Query().Get("error_description")

		if errorCode != "" {
			fmt.Printf("   ❌ Error Code: %s\n", errorCode)
			fmt.Printf("   ❌ Error Description: %s\n", errorDesc)
			errorMsg := fmt.Sprintf("%s: %s", errorCode, errorDesc)
			fmt.Fprintf(w, `
<!DOCTYPE html>
<html>
<head><title>Error</title></head>
<body style="font-family: Arial; padding: 50px; text-align: center;">
    <h1 style="color: red;">❌ Authorization Failed</h1>
    <p><strong>Error:</strong> %s</p>
    <p><strong>Description:</strong> %s</p>
    <p>Check your terminal for details.</p>
</body>
</html>`, errorCode, errorDesc)
			errorChan <- errorMsg
			return
		}

		if code == "" {
			fmt.Printf("   ❌ No code received (query params: %v)\n", r.URL.Query())
			fmt.Fprintf(w, "❌ No authorization code received")
			errorChan <- "No code in callback"
			return
		}

		fmt.Printf("   ✅ Authorization code: %s...\n", code[:20])
		fmt.Fprintf(w, `
<!DOCTYPE html>
<html>
<head><title>Success</title></head>
<body style="font-family: Arial; padding: 50px; text-align: center; background: linear-gradient(135deg, #667eea 0%, #764ba2 100%); color: white;">
    <div style="background: white; color: #333; padding: 40px; border-radius: 10px; max-width: 500px; margin: 0 auto;">
        <div style="font-size: 64px;">✅</div>
        <h1>Success!</h1>
        <p>TikTok authorization completed.</p>
        <p>Return to terminal to complete setup.</p>
    </div>
</body>
</html>`)
		codeChan <- code
	})

	go func() {
		if err := server.ListenAndServe(); err != http.ErrServerClosed {
			log.Printf("Server error: %v", err)
		}
	}()

	fmt.Printf("⏳ Waiting for you to authorize in browser...\n")
	fmt.Printf("   (Callback server running on localhost:8080)\n\n")

	select {
	case authCode := <-codeChan:
		server.Shutdown(context.Background())
		
		fmt.Printf("\n🔄 Exchanging authorization code for access token...\n")
		token, err := cfg.Exchange(context.Background(), authCode, codeVerifier)
		if err != nil {
			log.Fatalf("❌ Token exchange failed: %v", err)
		}

		tiktok.SaveToken(tokenFile, token)
		fmt.Printf("✅ Token saved to: %s\n", tokenFile)

		client, err := tiktok.NewClient(tokenFile)
		if err != nil {
			log.Fatalf("❌ Failed to create client: %v", err)
		}

		userInfo, err := client.GetUserInfo()
		if err != nil {
			log.Fatalf("❌ Failed to get user info: %v", err)
		}

		fmt.Printf("\n" + strings.Repeat("=", 80))
		fmt.Printf("\n✅ AUTHENTICATION SUCCESSFUL!\n")
		fmt.Printf("\n   User: %s\n", userInfo.DisplayName)
		fmt.Printf("   Open ID: %s\n", userInfo.OpenID)
		fmt.Printf("   Token: %s\n\n", tokenFile)
		fmt.Println(strings.Repeat("=", 80))

	case errMsg := <-errorChan:
		server.Shutdown(context.Background())
		fmt.Printf("\n" + strings.Repeat("=", 80))
		fmt.Printf("\n❌ AUTHORIZATION FAILED\n")
		fmt.Printf("\n   Error: %s\n\n", errMsg)
		fmt.Println(strings.Repeat("=", 80))
		os.Exit(1)
	}
}

func maskSecret(secret string) string {
	if len(secret) <= 8 {
		return strings.Repeat("*", len(secret))
	}
	return secret[:4] + strings.Repeat("*", len(secret)-8) + secret[len(secret)-4:]
}
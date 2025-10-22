package main

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run cmd/auth/instagram/main.go <username>")
		fmt.Println("Example: go run cmd/auth/instagram/main.go isaac_movieton")
		os.Exit(1)
	}

	username := os.Args[1]

	// Prompt for password
	fmt.Print("Enter Instagram password: ")
	var password string
	fmt.Scanln(&password)

	if password == "" {
		fmt.Println("Error: password cannot be empty")
		os.Exit(1)
	}

	// Instagram API URL
	apiURL := "http://localhost:8000"

	fmt.Printf("\nLogging into Instagram as @%s...\n", username)

	// First attempt: Login without 2FA code
	sessionID, needs2FA, err := login(apiURL, username, password, "")
	if err != nil && !needs2FA {
		fmt.Printf("❌ Login failed: %v\n", err)
		os.Exit(1)
	}

	// If 2FA is required, prompt for code and retry
	if needs2FA {
		fmt.Println("\n🔒 2FA code has been sent to your email")
		fmt.Print("Enter the 6-digit code: ")
		reader := bufio.NewReader(os.Stdin)
		verificationCode, _ := reader.ReadString('\n')
		verificationCode = strings.TrimSpace(verificationCode)

		if verificationCode == "" {
			fmt.Println("❌ 2FA code cannot be empty")
			os.Exit(1)
		}

		fmt.Println("\nVerifying 2FA code...")
		sessionID, _, err = login(apiURL, username, password, verificationCode)
		if err != nil {
			fmt.Printf("❌ 2FA verification failed: %v\n", err)
			os.Exit(1)
		}
	}

	// Save session
	sessionDir := "instagram_sessions"
	if err := os.MkdirAll(sessionDir, 0755); err != nil {
		fmt.Printf("❌ Failed to create session directory: %v\n", err)
		os.Exit(1)
	}

	sessionFile := filepath.Join(sessionDir, fmt.Sprintf("session_%s.txt", username))
	if err := os.WriteFile(sessionFile, []byte(sessionID), 0600); err != nil {
		fmt.Printf("❌ Failed to save session: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("\n✅ Successfully authenticated!\n")
	fmt.Printf("📁 Session saved to: %s\n", sessionFile)
	fmt.Printf("\n💡 Now you can upload videos with:\n")
	fmt.Printf("   go run cmd/distributor/main.go -video file.mp4 -platforms instagram\n")
}

func login(apiURL, username, password, verificationCode string) (string, bool, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()

	loginURL := fmt.Sprintf("%s/auth/login", apiURL)
	
	// Build form data
	formData := fmt.Sprintf("username=%s&password=%s", username, password)
	if verificationCode != "" {
		formData += fmt.Sprintf("&verification_code=%s", verificationCode)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", loginURL, strings.NewReader(formData))
	if err != nil {
		return "", false, err
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("accept", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", false, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", false, err
	}

	bodyStr := strings.TrimSpace(string(body))
	
	// Check if response is a simple quoted string (session ID)
	if strings.HasPrefix(bodyStr, `"`) && strings.HasSuffix(bodyStr, `"`) {
		// Remove quotes
		sessionID := strings.Trim(bodyStr, `"`)
		if len(sessionID) > 10 {  // Basic validation
			return sessionID, false, nil
		}
	}

	if resp.StatusCode != http.StatusOK {
		// Check if 2FA is required
		if strings.Contains(bodyStr, "challenge") || strings.Contains(bodyStr, "two_factor") || 
		   strings.Contains(bodyStr, "verification") {
			return "", true, fmt.Errorf("2FA required")
		}
		return "", false, fmt.Errorf("login failed (status %d): %s", resp.StatusCode, bodyStr)
	}

	// Try to parse as JSON
	var loginResp map[string]interface{}
	if err := json.Unmarshal(body, &loginResp); err != nil {
		return "", false, fmt.Errorf("unexpected response format: %s", bodyStr)
	}

	sessionID, ok := loginResp["sessionid"].(string)
	if !ok || sessionID == "" {
		return "", false, fmt.Errorf("no sessionid in response")
	}

	return sessionID, false, nil
}

package tiktok

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
)

const (
	authURL  = "https://www.tiktok.com/v2/auth/authorize/"
	tokenURL = "https://open.tiktokapis.com/v2/oauth/token/"
)

// Config holds TikTok OAuth configuration
type Config struct {
	ClientKey    string
	ClientSecret string
	RedirectURL  string
	Scopes       []string
}

// Token represents TikTok access token
type Token struct {
	AccessToken  string `json:"access_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int    `json:"expires_in"`
	RefreshToken string `json:"refresh_token,omitempty"`
	Scope        string `json:"scope"`
	OpenID       string `json:"open_id,omitempty"`
}

// generateCodeVerifier generates a random code verifier for PKCE
func generateCodeVerifier() string {
	bytes := make([]byte, 32)
	rand.Read(bytes)
	return base64.RawURLEncoding.EncodeToString(bytes)
}

// generateCodeChallenge creates SHA256 hash of code verifier
func generateCodeChallenge(verifier string) string {
	hash := sha256.Sum256([]byte(verifier))
	return base64.RawURLEncoding.EncodeToString(hash[:])
}

// GenerateCodeVerifier generates a random code verifier for PKCE (exported)
func GenerateCodeVerifier() string {
	return generateCodeVerifier()
}

// GenerateCodeChallenge creates SHA256 hash of code verifier (exported)
func GenerateCodeChallenge(verifier string) string {
	return generateCodeChallenge(verifier)
}

// GetAuthCodeURL generates the authorization URL with PKCE
func (c *Config) GetAuthCodeURL(state string, codeChallenge string) string {
	params := url.Values{}
	params.Set("client_key", c.ClientKey)
	params.Set("scope", joinScopes(c.Scopes))
	params.Set("response_type", "code")
	params.Set("redirect_uri", c.RedirectURL)
	params.Set("state", state)
	params.Set("code_challenge", codeChallenge)
	params.Set("code_challenge_method", "S256")

	return authURL + "?" + params.Encode()
}

// Exchange exchanges authorization code for access token
func (c *Config) Exchange(ctx context.Context, code string, codeVerifier string) (*Token, error) {
	data := url.Values{}
	data.Set("client_key", c.ClientKey)
	data.Set("client_secret", c.ClientSecret)
	data.Set("code", code)
	data.Set("grant_type", "authorization_code")
	data.Set("redirect_uri", c.RedirectURL)
	data.Set("code_verifier", codeVerifier)

	req, err := http.NewRequestWithContext(ctx, "POST", tokenURL, strings.NewReader(data.Encode()))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	// Read response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	// Debug: Print response
	fmt.Printf("\n🔍 TikTok Token Response:\n%s\n\n", string(body))

	// Try to parse as error first
	var errorResponse struct {
		Error            string `json:"error"`
		ErrorDescription string `json:"error_description"`
		LogID            string `json:"log_id"`
	}
	if err := json.Unmarshal(body, &errorResponse); err == nil && errorResponse.Error != "" {
		return nil, fmt.Errorf("TikTok error: %s - %s", errorResponse.Error, errorResponse.ErrorDescription)
	}

	// Parse success response
	var result struct {
		AccessToken      string `json:"access_token"`
		ExpiresIn        int    `json:"expires_in"`
		OpenID           string `json:"open_id"`
		RefreshExpiresIn int    `json:"refresh_expires_in"`
		RefreshToken     string `json:"refresh_token"`
		Scope            string `json:"scope"`
		TokenType        string `json:"token_type"`
	}

	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse token response: %w\nResponse: %s", err, string(body))
	}

	if result.AccessToken == "" {
		return nil, fmt.Errorf("no access token in response: %s", string(body))
	}

	return &Token{
		AccessToken:  result.AccessToken,
		TokenType:    result.TokenType,
		ExpiresIn:    result.ExpiresIn,
		RefreshToken: result.RefreshToken,
		Scope:        result.Scope,
		OpenID:       result.OpenID,
	}, nil
}

// SaveToken saves token to file
func SaveToken(path string, token *Token) error {
	data, err := json.MarshalIndent(token, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0600)
}

// LoadToken loads token from file
func LoadToken(path string) (*Token, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var token Token
	if err := json.Unmarshal(data, &token); err != nil {
		return nil, err
	}

	return &token, nil
}

// joinScopes joins scope array into comma-separated string
func joinScopes(scopes []string) string {
	result := ""
	for i, scope := range scopes {
		if i > 0 {
			result += ","
		}
		result += scope
	}
	return result
}

// ConfigFromJSON loads TikTok config from JSON file
func ConfigFromJSON(data []byte) (*Config, error) {
	var cfg struct {
		TikTok struct {
			ClientKey    string   `json:"client_key"`
			ClientSecret string   `json:"client_secret"`
			RedirectURL  string   `json:"redirect_url"`
			Scopes       []string `json:"scopes"`
		} `json:"tiktok"`
	}

	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}

	return &Config{
		ClientKey:    cfg.TikTok.ClientKey,
		ClientSecret: cfg.TikTok.ClientSecret,
		RedirectURL:  cfg.TikTok.RedirectURL,
		Scopes:       cfg.TikTok.Scopes,
	}, nil
}
package config

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"
)

const (
	redirectURI   = "http://127.0.0.1:8000/callback"
	authEndpoint  = "https://accounts.spotify.com/authorize"
	tokenEndpoint = "https://accounts.spotify.com/api/token"
	sessionCookie = "sid"
)

var scopes = []string{"user-read-email", "user-read-private"}

var (
	sessionStates = make(map[string]string)
	sessionTokens = make(map[string]*SpotifyToken)
	sessionMu     sync.RWMutex
)

type SpotifyToken struct {
	AccessToken  string    `json:"access_token"`
	TokenType    string    `json:"token_type"`
	RefreshToken string    `json:"refresh_token"`
	Scope        string    `json:"scope"`
	ExpiresIn    int       `json:"expires_in"`
	ExpiresAt    time.Time `json:"-"`
}

type SpotifyUser struct {
	ID          string `json:"id"`
	DisplayName string `json:"display_name"`
	Email       string `json:"email"`
}

// EnsureEnvVars loads Spotify credentials from environment or a .env file.
func EnsureEnvVars() error {
	clientID := os.Getenv("SPOTIFY_CLIENT_ID")
	clientSecret := os.Getenv("SPOTIFY_CLIENT_SECRET")
	if clientID != "" && clientSecret != "" {
		return nil
	}

	if err := loadDotEnv(".env"); err != nil {
		return fmt.Errorf("missing environment variables and failed to load .env: %w", err)
	}

	clientID = os.Getenv("SPOTIFY_CLIENT_ID")
	clientSecret = os.Getenv("SPOTIFY_CLIENT_SECRET")
	if clientID == "" || clientSecret == "" {
		return errors.New("SPOTIFY_CLIENT_ID or SPOTIFY_CLIENT_SECRET is empty even after loading .env")
	}
	return nil
}

// loadDotEnv is a minimal .env parser using only the standard library.
func loadDotEnv(path string) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}

		key := strings.TrimSpace(parts[0])
		value := strings.TrimSpace(parts[1])
		value = strings.Trim(value, `"'`)

		if key != "" && os.Getenv(key) == "" {
			os.Setenv(key, value)
		}
	}

	return scanner.Err()
}

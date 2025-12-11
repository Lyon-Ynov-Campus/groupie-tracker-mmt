package config

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

// HandleLogin initiates the Spotify OAuth flow.
func HandleLogin(w http.ResponseWriter, r *http.Request) {
	sid, err := getOrCreateSessionID(w, r)
	if err != nil {
		http.Error(w, "failed to create session", http.StatusInternalServerError)
		return
	}

	state, err := generateState()
	if err != nil {
		http.Error(w, "failed to generate state", http.StatusInternalServerError)
		return
	}

	sessionMu.Lock()
	sessionStates[sid] = state
	sessionMu.Unlock()

	authURL := buildAuthURL(state)
	http.Redirect(w, r, authURL, http.StatusTemporaryRedirect)
}

// HandleCallback processes the Spotify OAuth callback.
func HandleCallback(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	sid, err := readSessionID(r)
	if err != nil {
		http.Error(w, "missing session; start at /login", http.StatusUnauthorized)
		return
	}

	state := r.URL.Query().Get("state")
	sessionMu.RLock()
	expectedState := sessionStates[sid]
	sessionMu.RUnlock()
	if state == "" || state != expectedState {
		http.Error(w, "invalid state", http.StatusBadRequest)
		return
	}

	code := r.URL.Query().Get("code")
	if code == "" {
		http.Error(w, "missing code", http.StatusBadRequest)
		return
	}

	token, err := exchangeCodeForToken(ctx, code)
	if err != nil {
		log.Println("exchangeCodeForToken:", err)
		http.Error(w, "failed to exchange code for token", http.StatusInternalServerError)
		return
	}

	sessionMu.Lock()
	sessionTokens[sid] = token
	sessionMu.Unlock()

	fmt.Fprintln(w, "Authentication successful. You can now call /me")
}

// HandleMe returns the current user's Spotify profile.
func HandleMe(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	sid, err := readSessionID(r)
	if err != nil {
		http.Error(w, "not authenticated; hit /login first", http.StatusUnauthorized)
		return
	}

	sessionMu.RLock()
	token := sessionTokens[sid]
	sessionMu.RUnlock()

	if token == nil {
		http.Error(w, "not authenticated; hit /login first", http.StatusUnauthorized)
		return
	}

	if time.Now().After(token.ExpiresAt) {
		if token.RefreshToken == "" {
			http.Error(w, "token expired; re-run /login", http.StatusUnauthorized)
			return
		}
		refreshed, err := refreshToken(ctx, token.RefreshToken)
		if err != nil {
			log.Println("refreshToken:", err)
			http.Error(w, "token expired; re-run /login", http.StatusUnauthorized)
			return
		}
		if refreshed.RefreshToken == "" {
			refreshed.RefreshToken = token.RefreshToken
		}
		token = refreshed
		sessionMu.Lock()
		sessionTokens[sid] = token
		sessionMu.Unlock()
	}

	user, err := getCurrentUser(ctx, token.AccessToken)
	if err != nil {
		log.Println("getCurrentUser:", err)
		http.Error(w, "failed to fetch profile from Spotify", http.StatusBadGateway)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(user); err != nil {
		log.Println("encode user:", err)
	}
}

func buildAuthURL(state string) string {
	clientID := os.Getenv("SPOTIFY_CLIENT_ID")
	if clientID == "" {
		log.Fatal("SPOTIFY_CLIENT_ID is not set")
	}

	params := url.Values{}
	params.Set("client_id", clientID)
	params.Set("response_type", "code")
	params.Set("redirect_uri", redirectURI)
	params.Set("scope", strings.Join(scopes, " "))
	params.Set("state", state)

	return authEndpoint + "?" + params.Encode()
}

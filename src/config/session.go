package config

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"net/http"
)

// helps manage session IDs (e.g: state, session) via cookies
func getOrCreateSessionID(w http.ResponseWriter, r *http.Request) (string, error) {
	if sid, err := readSessionID(r); err == nil {
		return sid, nil
	}
	sid, err := generateState()
	if err != nil {
		return "", err
	}
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Value:    sid,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
	return sid, nil
}

// reads the session ID from the request cookies.
func readSessionID(r *http.Request) (string, error) {
	c, err := r.Cookie(sessionCookie)
	if err != nil || c.Value == "" {
		return "", errors.New("no session")
	}
	return c.Value, nil
}

// generate a random state string for oAuth
func generateState() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

package main

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

type OAuthConfig struct {
	ClientID     string
	ClientSecret string
	RedirectURI  string
	Scope        string
	AuthURL      string
	TokenURL     string
}

type pendingAuth struct {
	Verifier  string
	ExpiresAt time.Time
}

type GeminiAuthStatus struct {
	Authenticated     bool   `json:"authenticated"`
	Status            string `json:"status"`
	CallbackRoute     string `json:"callback_route"`
	TokenScope        string `json:"token_scope"`
	TokenEndpoint     string `json:"token_endpoint"`
	TokenSHA256Prefix string `json:"token_sha256_prefix,omitempty"`
	ExpiresAt         int64  `json:"expires_at,omitempty"`
}

type OAuthManager struct {
	cfg        OAuthConfig
	httpClient *http.Client

	mu          sync.RWMutex
	pending     map[string]pendingAuth
	accessToken string
	tokenPrefix string
	expiresAt   time.Time
}

func NewOAuthManager(cfg OAuthConfig, client *http.Client) *OAuthManager {
	if cfg.AuthURL == "" {
		cfg.AuthURL = "https://accounts.google.com/o/oauth2/v2/auth"
	}
	if cfg.TokenURL == "" {
		cfg.TokenURL = "https://oauth2.googleapis.com/token"
	}
	if cfg.Scope == "" {
		cfg.Scope = "https://www.googleapis.com/auth/cloud-platform"
	}
	if client == nil {
		client = &http.Client{Timeout: 10 * time.Second}
	}
	return &OAuthManager{
		cfg:        cfg,
		httpClient: client,
		pending:    make(map[string]pendingAuth),
	}
}

func randomBase64URL(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func pkceChallengeS256(verifier string) string {
	sum := sha256.Sum256([]byte(verifier))
	return base64.RawURLEncoding.EncodeToString(sum[:])
}

func (m *OAuthManager) HandleLogin(w http.ResponseWriter, r *http.Request) {
	if m.cfg.ClientID == "" || m.cfg.RedirectURI == "" {
		http.Error(w, "oauth2 client not configured", http.StatusServiceUnavailable)
		return
	}
	state, err := randomBase64URL(32)
	if err != nil {
		http.Error(w, "entropy failure", http.StatusInternalServerError)
		return
	}
	verifier, err := randomBase64URL(32)
	if err != nil {
		http.Error(w, "entropy failure", http.StatusInternalServerError)
		return
	}

	m.mu.Lock()
	m.pending[state] = pendingAuth{
		Verifier:  verifier,
		ExpiresAt: time.Now().Add(5 * time.Minute),
	}
	m.mu.Unlock()

	q := url.Values{}
	q.Set("client_id", m.cfg.ClientID)
	q.Set("redirect_uri", m.cfg.RedirectURI)
	q.Set("response_type", "code")
	q.Set("scope", m.cfg.Scope)
	q.Set("state", state)
	q.Set("code_challenge", pkceChallengeS256(verifier))
	q.Set("code_challenge_method", "S256")
	q.Set("access_type", "offline")

	http.Redirect(w, r, m.cfg.AuthURL+"?"+q.Encode(), http.StatusFound)
}

func (m *OAuthManager) HandleCallback(w http.ResponseWriter, r *http.Request) {
	state := r.URL.Query().Get("state")
	code := r.URL.Query().Get("code")
	if state == "" || code == "" {
		http.Error(w, "missing state or code", http.StatusBadRequest)
		return
	}

	m.mu.Lock()
	entry, ok := m.pending[state]
	if ok {
		delete(m.pending, state)
	}
	m.mu.Unlock()

	if !ok || time.Now().After(entry.ExpiresAt) {
		http.Error(w, "invalid or expired state", http.StatusBadRequest)
		return
	}

	form := url.Values{}
	form.Set("grant_type", "authorization_code")
	form.Set("code", code)
	form.Set("client_id", m.cfg.ClientID)
	form.Set("client_secret", m.cfg.ClientSecret)
	form.Set("redirect_uri", m.cfg.RedirectURI)
	form.Set("code_verifier", entry.Verifier)

	req, err := http.NewRequestWithContext(r.Context(), http.MethodPost, m.cfg.TokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		http.Error(w, "failed to build token request", http.StatusInternalServerError)
		return
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := m.httpClient.Do(req)
	if err != nil {
		http.Error(w, fmt.Sprintf("token exchange failed: %v", err), http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		http.Error(w, "token endpoint rejected code", http.StatusUnauthorized)
		return
	}

	var tok struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int64  `json:"expires_in"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&tok); err != nil || tok.AccessToken == "" || tok.ExpiresIn <= 0 {
		http.Error(w, "malformed token response", http.StatusBadGateway)
		return
	}

	digest := sha256.Sum256([]byte(tok.AccessToken))
	prefix := hex.EncodeToString(digest[:4])

	m.mu.Lock()
	m.accessToken = tok.AccessToken
	m.tokenPrefix = prefix
	m.expiresAt = time.Now().Add(time.Duration(tok.ExpiresIn) * time.Second)
	m.mu.Unlock()

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(m.Status())
}

func (m *OAuthManager) Status() GeminiAuthStatus {
	m.mu.RLock()
	defer m.mu.RUnlock()

	valid := m.accessToken != "" && time.Now().Before(m.expiresAt)
	status := "UNAUTHENTICATED"
	var exp int64
	prefix := ""
	if valid {
		status = "VERIFIED_TOKEN"
		exp = m.expiresAt.Unix()
		prefix = m.tokenPrefix
	}
	return GeminiAuthStatus{
		Authenticated:     valid,
		Status:            status,
		CallbackRoute:     "/api/auth/gemini/callback",
		TokenScope:        m.cfg.Scope,
		TokenEndpoint:     m.cfg.TokenURL,
		TokenSHA256Prefix: prefix,
		ExpiresAt:         exp,
	}
}

package oauth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"math"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

const (
	callbackRoute            = "/api/auth/gemini/callback"
	authStateTTL             = 5 * time.Minute
	defaultHTTPTimeout       = 10 * time.Second
	maxPendingAuthorizations = 1024
	maxTokenResponseBytes    = 1 << 20
)

var (
	ErrInvalidConfig = errors.New("oauth: invalid configuration")
)

type Config struct {
	ClientID     string
	ClientSecret string
	RedirectURI  string
	Scope        string
	AuthURL      string
	TokenURL     string
}

type pendingAuth struct {
	verifier  string
	expiresAt time.Time
}

type Status struct {
	Authenticated bool   `json:"authenticated"`
	Status        string `json:"status"`
	CallbackRoute string `json:"callback_route"`
	TokenScope    string `json:"token_scope"`
	ExpiresAt     int64  `json:"expires_at,omitempty"`
}

type Manager struct {
	cfg        Config
	httpClient *http.Client
	now        func() time.Time

	mu          sync.Mutex
	pending     map[string]pendingAuth
	accessToken []byte
	expiresAt   time.Time
}

func NewManager(cfg Config, client *http.Client) (*Manager, error) {
	if strings.TrimSpace(cfg.ClientID) == "" ||
		strings.TrimSpace(cfg.RedirectURI) == "" ||
		strings.TrimSpace(cfg.Scope) == "" ||
		strings.ContainsAny(cfg.ClientID+cfg.Scope, "\x00\r\n") ||
		!validURL(cfg.AuthURL, true) ||
		!validURL(cfg.TokenURL, false) ||
		!validURL(cfg.RedirectURI, true) {
		return nil, ErrInvalidConfig
	}
	if client == nil {
		client = &http.Client{}
	}
	clientCopy := *client
	if clientCopy.Timeout <= 0 {
		clientCopy.Timeout = defaultHTTPTimeout
	}
	// Never forward authorization codes or client credentials through redirects.
	clientCopy.CheckRedirect = func(_ *http.Request, _ []*http.Request) error {
		return http.ErrUseLastResponse
	}

	return &Manager{
		cfg:        cfg,
		httpClient: &clientCopy,
		now:        time.Now,
		pending:    make(map[string]pendingAuth),
	}, nil
}

func validURL(raw string, allowQuery bool) bool {
	u, err := url.Parse(raw)
	if err != nil || u == nil || u.Opaque != "" || u.Hostname() == "" ||
		u.User != nil || u.Fragment != "" || (!allowQuery && u.RawQuery != "") {
		return false
	}
	if _, err := url.ParseQuery(u.RawQuery); err != nil {
		return false
	}
	switch strings.ToLower(u.Scheme) {
	case "https":
		return true
	case "http":
		host := strings.ToLower(u.Hostname())
		if host == "localhost" {
			return true
		}
		ip := net.ParseIP(host)
		return ip != nil && ip.IsLoopback()
	default:
		return false
	}
}

func randomBase64URL(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func PKCEChallengeS256(verifier string) string {
	sum := sha256.Sum256([]byte(verifier))
	return base64.RawURLEncoding.EncodeToString(sum[:])
}

func (m *Manager) HandleLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	state, err := randomBase64URL(32)
	if err != nil {
		http.Error(w, "unable to start authorization", http.StatusInternalServerError)
		return
	}
	verifier, err := randomBase64URL(32)
	if err != nil {
		http.Error(w, "unable to start authorization", http.StatusInternalServerError)
		return
	}

	now := m.now()
	m.mu.Lock()
	for key, pending := range m.pending {
		if !now.Before(pending.expiresAt) {
			delete(m.pending, key)
		}
	}
	if len(m.pending) >= maxPendingAuthorizations {
		m.mu.Unlock()
		http.Error(w, "too many pending authorizations", http.StatusServiceUnavailable)
		return
	}
	m.pending[state] = pendingAuth{verifier: verifier, expiresAt: now.Add(authStateTTL)}
	m.mu.Unlock()

	authURL, _ := url.Parse(m.cfg.AuthURL)
	query := authURL.Query()
	query.Set("client_id", m.cfg.ClientID)
	query.Set("redirect_uri", m.cfg.RedirectURI)
	query.Set("response_type", "code")
	query.Set("scope", m.cfg.Scope)
	query.Set("state", state)
	query.Set("code_challenge", PKCEChallengeS256(verifier))
	query.Set("code_challenge_method", "S256")
	authURL.RawQuery = query.Encode()

	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Referrer-Policy", "no-referrer")
	http.Redirect(w, r, authURL.String(), http.StatusFound)
}

func (m *Manager) HandleCallback(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Referrer-Policy", "no-referrer")
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	query, err := url.ParseQuery(r.URL.RawQuery)
	if err != nil || len(query["state"]) != 1 || len(query.Get("state")) != 43 {
		http.Error(w, "invalid authorization response", http.StatusBadRequest)
		return
	}
	state := query.Get("state")
	m.mu.Lock()
	pending, ok := m.pending[state]
	if ok {
		delete(m.pending, state)
	}
	m.mu.Unlock()
	if !ok || !m.now().Before(pending.expiresAt) {
		http.Error(w, "invalid or expired authorization state", http.StatusBadRequest)
		return
	}

	if len(query["error"]) > 1 || len(query["code"]) > 1 {
		http.Error(w, "invalid authorization response", http.StatusBadRequest)
		return
	}
	if query.Get("error") != "" {
		http.Error(w, "authorization was not granted", http.StatusBadRequest)
		return
	}
	code := query.Get("code")
	if code == "" || len(code) > 4096 {
		http.Error(w, "invalid authorization response", http.StatusBadRequest)
		return
	}

	form := url.Values{
		"grant_type":    {"authorization_code"},
		"code":          {code},
		"client_id":     {m.cfg.ClientID},
		"redirect_uri":  {m.cfg.RedirectURI},
		"code_verifier": {pending.verifier},
	}
	if m.cfg.ClientSecret != "" {
		form.Set("client_secret", m.cfg.ClientSecret)
	}
	req, err := http.NewRequestWithContext(r.Context(), http.MethodPost, m.cfg.TokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		http.Error(w, "unable to exchange authorization code", http.StatusInternalServerError)
		return
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := m.httpClient.Do(req)
	if err != nil {
		http.Error(w, "token exchange failed", http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		http.Error(w, "token endpoint rejected authorization code", http.StatusBadGateway)
		return
	}

	var tokenResponse struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int64  `json:"expires_in"`
	}
	reader := &io.LimitedReader{R: resp.Body, N: maxTokenResponseBytes + 1}
	decoder := json.NewDecoder(reader)
	if err := decoder.Decode(&tokenResponse); err != nil ||
		!validAccessToken(tokenResponse.AccessToken) ||
		tokenResponse.ExpiresIn <= 0 ||
		tokenResponse.ExpiresIn > math.MaxInt64/int64(time.Second) ||
		reader.N <= 0 {
		http.Error(w, "malformed token response", http.StatusBadGateway)
		return
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		http.Error(w, "malformed token response", http.StatusBadGateway)
		return
	}

	expiresAt := m.now().Add(time.Duration(tokenResponse.ExpiresIn) * time.Second)
	m.mu.Lock()
	m.clearTokenLocked()
	m.accessToken = []byte(tokenResponse.AccessToken)
	m.expiresAt = expiresAt
	m.mu.Unlock()
	tokenResponse.AccessToken = ""

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(m.Status())
}

func (m *Manager) AccessToken() (string, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if len(m.accessToken) == 0 || !m.now().Before(m.expiresAt) {
		m.clearTokenLocked()
		return "", false
	}
	return string(m.accessToken), true
}

func (m *Manager) Status() Status {
	m.mu.Lock()
	defer m.mu.Unlock()
	authenticated := len(m.accessToken) > 0 && m.now().Before(m.expiresAt)
	if !authenticated {
		m.clearTokenLocked()
	}
	status := "UNAUTHENTICATED"
	var expiresAt int64
	if authenticated {
		status = "VERIFIED_TOKEN"
		expiresAt = m.expiresAt.Unix()
	}
	return Status{
		Authenticated: authenticated,
		Status:        status,
		CallbackRoute: callbackRoute,
		TokenScope:    m.cfg.Scope,
		ExpiresAt:     expiresAt,
	}
}

func (m *Manager) clearTokenLocked() {
	for i := range m.accessToken {
		m.accessToken[i] = 0
	}
	m.accessToken = nil
	m.expiresAt = time.Time{}
}

func validAccessToken(token string) bool {
	if token == "" {
		return false
	}
	padding := false
	hasContent := false
	for i := 0; i < len(token); i++ {
		char := token[i]
		if char == '=' {
			padding = true
			continue
		}
		if padding ||
			!(char >= 'a' && char <= 'z') &&
				!(char >= 'A' && char <= 'Z') &&
				!(char >= '0' && char <= '9') &&
				!strings.ContainsRune("-._~+/", rune(char)) {
			return false
		}
		hasContent = true
	}
	return hasContent
}

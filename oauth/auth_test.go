package oauth

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func testConfig(tokenURL string) Config {
	return Config{
		ClientID:     "test-client-id",
		ClientSecret: "test-client-secret",
		RedirectURI:  "http://127.0.0.1/callback",
		Scope:        "https://www.googleapis.com/auth/cloud-platform",
		AuthURL:      "https://accounts.example.test/authorize",
		TokenURL:     tokenURL,
	}
}

func newTestManager(t *testing.T, cfg Config, client *http.Client) *Manager {
	t.Helper()
	manager, err := NewManager(cfg, client)
	if err != nil {
		t.Fatalf("NewManager() error = %v", err)
	}
	return manager
}

func startLogin(t *testing.T, manager *Manager) (string, string) {
	t.Helper()
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/api/auth/gemini/login", nil)
	manager.HandleLogin(recorder, request)
	if recorder.Code != http.StatusFound {
		t.Fatalf("HandleLogin() status = %d, want %d: %s", recorder.Code, http.StatusFound, recorder.Body.String())
	}
	location, err := url.Parse(recorder.Header().Get("Location"))
	if err != nil {
		t.Fatalf("parse authorization redirect: %v", err)
	}
	return location.Query().Get("state"), location.Query().Get("code_challenge")
}

func TestPKCEChallengeS256(t *testing.T) {
	const verifier = "dBjftJeZ4CVP-mB92K27uhbUJU1p1r_wW1gFWFOEjXk"
	const want = "E9Melhoa2OwvFrEMTJguCHaoeK1t8URWbuGJSstw-cM"
	if got := PKCEChallengeS256(verifier); got != want {
		t.Fatalf("PKCEChallengeS256() = %q, want %q", got, want)
	}
}

func TestHandleLoginCreatesPKCERedirect(t *testing.T) {
	cfg := testConfig("https://tokens.example.test/token")
	cfg.AuthURL = "https://accounts.example.test/authorize?prompt=consent"
	manager := newTestManager(t, cfg, nil)

	recorder := httptest.NewRecorder()
	manager.HandleLogin(recorder, httptest.NewRequest(http.MethodGet, "/login", nil))
	if recorder.Code != http.StatusFound {
		t.Fatalf("HandleLogin() status = %d, want %d", recorder.Code, http.StatusFound)
	}
	if recorder.Header().Get("Cache-Control") != "no-store" || recorder.Header().Get("Referrer-Policy") != "no-referrer" {
		t.Fatalf("missing sensitive redirect cache protections: %v", recorder.Header())
	}
	location, err := url.Parse(recorder.Header().Get("Location"))
	if err != nil {
		t.Fatalf("parse authorization redirect: %v", err)
	}
	query := location.Query()
	state := query.Get("state")
	challenge := query.Get("code_challenge")
	if query.Get("client_id") != cfg.ClientID ||
		query.Get("redirect_uri") != cfg.RedirectURI ||
		query.Get("response_type") != "code" ||
		query.Get("scope") != cfg.Scope ||
		query.Get("code_challenge_method") != "S256" ||
		query.Get("prompt") != "consent" ||
		len(state) != 43 || len(challenge) != 43 {
		t.Fatalf("unexpected authorization redirect query: %v", query)
	}
	if strings.Contains(recorder.Header().Get("Location"), cfg.ClientSecret) {
		t.Fatal("client secret leaked into authorization redirect")
	}
	pending, ok := manager.pending[state]
	if !ok || PKCEChallengeS256(pending.verifier) != challenge {
		t.Fatal("pending verifier does not match the S256 challenge")
	}
}

func TestHandleLoginRejectsNonGET(t *testing.T) {
	manager := newTestManager(t, testConfig("https://tokens.example.test/token"), nil)
	recorder := httptest.NewRecorder()
	manager.HandleLogin(recorder, httptest.NewRequest(http.MethodPost, "/login", nil))
	if recorder.Code != http.StatusMethodNotAllowed || recorder.Header().Get("Allow") != http.MethodGet {
		t.Fatalf("unexpected method response: %d %v", recorder.Code, recorder.Header())
	}
}

func TestNewManagerRequiresSafeExplicitConfiguration(t *testing.T) {
	valid := testConfig("https://tokens.example.test/token")
	if _, err := NewManager(valid, nil); err != nil {
		t.Fatalf("valid configuration rejected: %v", err)
	}
	tests := []struct {
		name   string
		change func(*Config)
	}{
		{"missing authorization URL", func(c *Config) { c.AuthURL = "" }},
		{"missing token URL", func(c *Config) { c.TokenURL = "" }},
		{"missing client ID", func(c *Config) { c.ClientID = "" }},
		{"missing scope", func(c *Config) { c.Scope = "" }},
		{"insecure remote token URL", func(c *Config) { c.TokenURL = "http://token.example.test/token" }},
		{"token URL query", func(c *Config) { c.TokenURL = "https://tokens.example.test/token?secret=x" }},
		{"insecure remote callback", func(c *Config) { c.RedirectURI = "http://callback.example.test/callback" }},
		{"URL userinfo", func(c *Config) { c.AuthURL = "https://user:pass@accounts.example.test/auth" }},
		{"malformed authorization query", func(c *Config) { c.AuthURL = "https://accounts.example.test/auth?bad=%zz" }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			cfg := valid
			test.change(&cfg)
			if _, err := NewManager(cfg, nil); err == nil {
				t.Fatal("NewManager() accepted invalid configuration")
			}
		})
	}
}

func TestOAuthPKCEFlow(t *testing.T) {
	const accessToken = "ya29.test-token-value"
	var seenVerifier string
	tokenServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.Header.Get("Content-Type") != "application/x-www-form-urlencoded" {
			http.Error(w, "unexpected token request", http.StatusBadRequest)
			return
		}
		if err := r.ParseForm(); err != nil {
			http.Error(w, "bad form", http.StatusBadRequest)
			return
		}
		if r.Form.Get("grant_type") != "authorization_code" ||
			r.Form.Get("code") != "valid-auth-code" ||
			r.Form.Get("client_id") != "test-client-id" ||
			r.Form.Get("client_secret") != "test-client-secret" ||
			r.Form.Get("redirect_uri") != "http://127.0.0.1/callback" ||
			r.Form.Get("code_verifier") == "" {
			http.Error(w, "invalid grant", http.StatusUnauthorized)
			return
		}
		seenVerifier = r.Form.Get("code_verifier")
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprintf(w, `{"access_token":%q,"expires_in":3600}`, accessToken)
	}))
	defer tokenServer.Close()

	manager := newTestManager(t, testConfig(tokenServer.URL), tokenServer.Client())
	if status := manager.Status(); status.Authenticated || status.Status != "UNAUTHENTICATED" {
		t.Fatalf("initial status = %+v, want UNAUTHENTICATED", status)
	}

	state, challenge := startLogin(t, manager)
	forged := httptest.NewRecorder()
	manager.HandleCallback(forged, httptest.NewRequest(http.MethodGet, "/callback?state=forged&code=valid-auth-code", nil))
	if forged.Code != http.StatusBadRequest || manager.Status().Authenticated {
		t.Fatalf("forged state response = %d; authenticated = %v", forged.Code, manager.Status().Authenticated)
	}

	callback := httptest.NewRecorder()
	manager.HandleCallback(callback, httptest.NewRequest(http.MethodGet, "/callback?state="+url.QueryEscape(state)+"&code=valid-auth-code", nil))
	if callback.Code != http.StatusOK {
		t.Fatalf("callback status = %d, want %d: %s", callback.Code, http.StatusOK, callback.Body.String())
	}
	if PKCEChallengeS256(seenVerifier) != challenge {
		t.Fatal("token request verifier did not match authorization challenge")
	}
	if strings.Contains(callback.Body.String(), accessToken) || strings.Contains(callback.Body.String(), "token_sha256") {
		t.Fatal("callback response exposed access token material")
	}
	var status Status
	if err := json.Unmarshal(callback.Body.Bytes(), &status); err != nil {
		t.Fatalf("decode callback status: %v", err)
	}
	if !status.Authenticated || status.Status != "VERIFIED_TOKEN" || status.TokenScope == "" {
		t.Fatalf("unexpected authenticated status: %+v", status)
	}
	if got, ok := manager.AccessToken(); !ok || got != accessToken {
		t.Fatal("manager did not retain the access token")
	}

	replay := httptest.NewRecorder()
	manager.HandleCallback(replay, httptest.NewRequest(http.MethodGet, "/callback?state="+url.QueryEscape(state)+"&code=valid-auth-code", nil))
	if replay.Code != http.StatusBadRequest {
		t.Fatalf("replayed state status = %d, want %d", replay.Code, http.StatusBadRequest)
	}
}

func TestCallbackRejectsInvalidAndExpiredState(t *testing.T) {
	manager := newTestManager(t, testConfig("https://tokens.example.test/token"), nil)
	tests := []struct {
		name string
		path string
	}{
		{"missing state", "/callback?code=code"},
		{"forged state", "/callback?state=forged&code=code"},
		{"duplicate state", "/callback?state=one&state=two&code=code"},
		{"malformed query", "/callback?state=%zz&code=code"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			manager.HandleCallback(recorder, httptest.NewRequest(http.MethodGet, test.path, nil))
			if recorder.Code != http.StatusBadRequest {
				t.Fatalf("callback status = %d, want %d", recorder.Code, http.StatusBadRequest)
			}
		})
	}

	state, _ := startLogin(t, manager)
	manager.mu.Lock()
	pending := manager.pending[state]
	pending.expiresAt = manager.now().Add(-time.Second)
	manager.pending[state] = pending
	manager.mu.Unlock()
	expired := httptest.NewRecorder()
	manager.HandleCallback(expired, httptest.NewRequest(http.MethodGet, "/callback?state="+state+"&code=code", nil))
	if expired.Code != http.StatusBadRequest {
		t.Fatalf("expired state status = %d, want %d", expired.Code, http.StatusBadRequest)
	}
}

func TestCallbackOAuthDenialConsumesStateWithoutExchange(t *testing.T) {
	var exchanges atomic.Int32
	tokenServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		exchanges.Add(1)
		_, _ = w.Write([]byte(`{"access_token":"unexpected","expires_in":3600}`))
	}))
	defer tokenServer.Close()
	manager := newTestManager(t, testConfig(tokenServer.URL), tokenServer.Client())
	state, _ := startLogin(t, manager)

	denied := httptest.NewRecorder()
	manager.HandleCallback(denied, httptest.NewRequest(http.MethodGet, "/callback?state="+state+"&error=access_denied&error_description=private", nil))
	if denied.Code != http.StatusBadRequest || strings.Contains(denied.Body.String(), "private") || exchanges.Load() != 0 {
		t.Fatalf("denial response = %d %q; exchanges = %d", denied.Code, denied.Body.String(), exchanges.Load())
	}
	replay := httptest.NewRecorder()
	manager.HandleCallback(replay, httptest.NewRequest(http.MethodGet, "/callback?state="+state+"&code=code", nil))
	if replay.Code != http.StatusBadRequest {
		t.Fatalf("denial state replay status = %d, want %d", replay.Code, http.StatusBadRequest)
	}
}

func TestCallbackRejectsTokenEndpointFailuresWithoutLeakingDetails(t *testing.T) {
	tests := []struct {
		name string
		body string
		code int
	}{
		{"upstream error", `{"error":"invalid_grant","error_description":"test-client-secret"}`, http.StatusBadRequest},
		{"malformed JSON", `{`, http.StatusOK},
		{"missing token", `{"expires_in":3600}`, http.StatusOK},
		{"invalid token characters", `{"access_token":"bad token","expires_in":3600}`, http.StatusOK},
		{"missing expiry", `{"access_token":"ya29.test"}`, http.StatusOK},
		{"nonpositive expiry", `{"access_token":"ya29.test","expires_in":0}`, http.StatusOK},
		{"overflowing expiry", `{"access_token":"ya29.test","expires_in":9223372036854775807}`, http.StatusOK},
		{"trailing JSON", `{"access_token":"ya29.test","expires_in":3600} {}`, http.StatusOK},
		{"oversized response", strings.Repeat(" ", maxTokenResponseBytes+2), http.StatusOK},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			tokenServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(test.code)
				_, _ = w.Write([]byte(test.body))
			}))
			defer tokenServer.Close()
			manager := newTestManager(t, testConfig(tokenServer.URL), tokenServer.Client())
			state, _ := startLogin(t, manager)

			callback := httptest.NewRecorder()
			manager.HandleCallback(callback, httptest.NewRequest(http.MethodGet, "/callback?state="+state+"&code=code", nil))
			if callback.Code != http.StatusBadGateway {
				t.Fatalf("callback status = %d, want %d", callback.Code, http.StatusBadGateway)
			}
			if callback.Header().Get("Cache-Control") != "no-store" || callback.Header().Get("Referrer-Policy") != "no-referrer" {
				t.Fatalf("failure response lacks no-store protections: %v", callback.Header())
			}
			if strings.Contains(callback.Body.String(), "test-client-secret") || manager.Status().Authenticated {
				t.Fatalf("failure leaked data or authenticated: %q, %+v", callback.Body.String(), manager.Status())
			}
		})
	}
}

func TestTokenExchangeDoesNotFollowRedirects(t *testing.T) {
	var destinationRequests atomic.Int32
	destination := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		destinationRequests.Add(1)
		_, _ = w.Write([]byte(`{"access_token":"ya29.test","expires_in":3600}`))
	}))
	defer destination.Close()
	redirector := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Location", destination.URL)
		w.WriteHeader(http.StatusTemporaryRedirect)
	}))
	defer redirector.Close()
	manager := newTestManager(t, testConfig(redirector.URL), redirector.Client())
	state, _ := startLogin(t, manager)

	callback := httptest.NewRecorder()
	manager.HandleCallback(callback, httptest.NewRequest(http.MethodGet, "/callback?state="+state+"&code=code", nil))
	if callback.Code != http.StatusBadGateway || destinationRequests.Load() != 0 || manager.Status().Authenticated {
		t.Fatalf("redirect response = %d, destination requests = %d", callback.Code, destinationRequests.Load())
	}
}

func TestTokenExpiresAndIsCleared(t *testing.T) {
	tokenServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"access_token":"ya29.test","expires_in":1}`))
	}))
	defer tokenServer.Close()
	manager := newTestManager(t, testConfig(tokenServer.URL), tokenServer.Client())
	now := time.Now()
	manager.now = func() time.Time { return now }
	state, _ := startLogin(t, manager)

	callback := httptest.NewRecorder()
	manager.HandleCallback(callback, httptest.NewRequest(http.MethodGet, "/callback?state="+state+"&code=code", nil))
	if callback.Code != http.StatusOK {
		t.Fatalf("callback status = %d: %s", callback.Code, callback.Body.String())
	}
	now = now.Add(2 * time.Second)
	if status := manager.Status(); status.Authenticated || status.Status != "UNAUTHENTICATED" {
		t.Fatalf("expired status = %+v", status)
	}
	if len(manager.accessToken) != 0 {
		t.Fatal("expired token bytes were not cleared")
	}
}

func TestPublicClientOmitsClientSecret(t *testing.T) {
	var gotSecret string
	tokenServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		gotSecret = r.Form.Get("client_secret")
		_, _ = w.Write([]byte(`{"access_token":"ya29.test","expires_in":3600}`))
	}))
	defer tokenServer.Close()
	cfg := testConfig(tokenServer.URL)
	cfg.ClientSecret = ""
	manager := newTestManager(t, cfg, tokenServer.Client())
	state, _ := startLogin(t, manager)

	callback := httptest.NewRecorder()
	manager.HandleCallback(callback, httptest.NewRequest(http.MethodGet, "/callback?state="+state+"&code=code", nil))
	if callback.Code != http.StatusOK || gotSecret != "" {
		t.Fatalf("public client callback status = %d, secret field = %q", callback.Code, gotSecret)
	}
}

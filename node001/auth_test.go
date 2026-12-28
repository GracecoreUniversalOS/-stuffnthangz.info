package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

func TestGeminiOAuthFlow(t *testing.T) {
	var seenVerifier string
	mockTokenSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			http.Error(w, "bad form", http.StatusBadRequest)
			return
		}
		if r.Form.Get("code") != "valid-auth-code" || r.Form.Get("code_verifier") == "" {
			http.Error(w, "invalid grant", http.StatusUnauthorized)
			return
		}
		seenVerifier = r.Form.Get("code_verifier")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"access_token":"ya29.test-token-value","expires_in":3600}`))
	}))
	defer mockTokenSrv.Close()

	mgr := NewOAuthManager(OAuthConfig{
		ClientID:     "test-client-id",
		ClientSecret: "test-client-secret",
		RedirectURI:  "http://127.0.0",
		TokenURL:     mockTokenSrv.URL,
	}, mockTokenSrv.Client())

	if st := mgr.Status(); st.Authenticated || st.Status != "UNAUTHENTICATED" {
		t.Fatalf("expected initial UNAUTHENTICATED, got %+v", st)
	}

	loginRec := httptest.NewRecorder()
	mgr.HandleLogin(loginRec, httptest.NewRequest(http.MethodGet, "/api/auth/gemini/login", nil))
	if loginRec.Code != http.StatusFound {
		t.Fatalf("expected 302 redirect, got %d", loginRec.Code)
	}
	loc, err := url.Parse(loginRec.Header().Get("Location"))
	if err != nil {
		t.Fatalf("invalid redirect location: %v", err)
	}
	state := loc.Query().Get("state")
	challenge := loc.Query().Get("code_challenge")

	badRec := httptest.NewRecorder()
	mgr.HandleCallback(badRec, httptest.NewRequest(http.MethodGet, "/api/auth/gemini/callback?state=forged&code=valid-auth-code", nil))
	if badRec.Code != http.StatusBadRequest || mgr.Status().Authenticated {
		t.Fatalf("expected forged state rejection, got code=%d", badRec.Code)
	}

	cbRec := httptest.NewRecorder()
	mgr.HandleCallback(cbRec, httptest.NewRequest(http.MethodGet, "/api/auth/gemini/callback?state="+state+"&code=valid-auth-code", nil))
	if cbRec.Code != http.StatusOK {
		t.Fatalf("expected 200 callback, got %d: %s", cbRec.Code, cbRec.Body.String())
	}
	if pkceChallengeS256(seenVerifier) != challenge {
		t.Fatalf("PKCE verifier did not match S256 challenge")
	}

	var st GeminiAuthStatus
	if err := json.Unmarshal(cbRec.Body.Bytes(), &st); err != nil || !st.Authenticated || st.TokenSHA256Prefix == "" {
		t.Fatalf("expected verified token status, got %+v (err=%v)", st, err)
	}

	replayRec := httptest.NewRecorder()
	mgr.HandleCallback(replayRec, httptest.NewRequest(http.MethodGet, "/api/auth/gemini/callback?state="+state+"&code=valid-auth-code", nil))
	if replayRec.Code != http.StatusBadRequest {
		t.Fatalf("expected replay rejection (400), got %d", replayRec.Code)
	}
}

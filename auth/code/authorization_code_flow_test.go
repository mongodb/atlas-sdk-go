// Copyright 2026 MongoDB Inc
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package code

import (
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"golang.org/x/oauth2"
)

func authServerMetadataForConfig(c *Config, authorizationEndpoint, tokenEndpoint, revocationEndpoint string) *AuthServerMetadata {
	return &AuthServerMetadata{
		Issuer:                c.AuthServerURL.String(),
		AuthorizationEndpoint: authorizationEndpoint,
		TokenEndpoint:         tokenEndpoint,
		RevocationEndpoint:    revocationEndpoint,
	}
}

func TestGenerateVerifier(t *testing.T) {
	verifier := GenerateVerifier()
	if len(verifier) != 43 {
		t.Errorf("verifier length = %d, expected 43", len(verifier))
	}
	verifierBytes, err := base64.RawURLEncoding.DecodeString(verifier)
	if err != nil || len(verifierBytes) != 32 {
		t.Errorf("verifier = %q, expected 32 bytes of base64url-encoded randomness", verifier)
	}
	if verifier == GenerateVerifier() {
		t.Error("two calls generated the same code verifier")
	}
}

func TestGenerateState(t *testing.T) {
	state, err := GenerateState()
	if err != nil {
		t.Fatalf("GenerateState() returned error: %v", err)
	}
	if len(state) != 43 {
		t.Errorf("state length = %d, expected 43", len(state))
	}
	other, err := GenerateState()
	if err != nil {
		t.Fatalf("second GenerateState() returned error: %v", err)
	}
	if state == other {
		t.Error("two calls generated the same state")
	}
}

func TestConfig_DiscoverProductionAuthServer(t *testing.T) {
	const metadataJSON = `{
		"issuer": "https://authorize.mongodb.com",
		"authorization_endpoint": "https://cloud.mongodb.com/oauth/authorize",
		"token_endpoint": "https://authorize.mongodb.com/tokens",
		"revocation_endpoint": "https://authorize.mongodb.com/tokens/revoke",
		"client_id_metadata_document_supported": true,
		"code_challenge_methods_supported": ["S256"]
	}`
	var requestedURL string
	client := &http.Client{Transport: authServerRoundTripper(func(r *http.Request) (*http.Response, error) {
		requestedURL = r.URL.String()
		header := make(http.Header)
		header.Set("Cache-Control", "max-age=3600")
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     header,
			Body:       io.NopCloser(strings.NewReader(metadataJSON)),
			Request:    r,
		}, nil
	})}
	c := NewConfig(client)
	metadata, resp, err := c.DiscoverAuthServer(ctx)
	if err != nil {
		t.Fatalf("DiscoverAuthServer() returned error: %v", err)
	}
	if got, want := requestedURL, DefaultAuthServerURL+"/.well-known/oauth-authorization-server"; got != want {
		t.Errorf("discovery URL = %q, expected %q", got, want)
	}
	if resp == nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("response = %v, expected HTTP 200", resp)
	}
	if metadata.Issuer != DefaultAuthServerURL {
		t.Errorf("issuer = %q, expected %q", metadata.Issuer, DefaultAuthServerURL)
	}
	if metadata.AuthorizationEndpoint != "https://cloud.mongodb.com/oauth/authorize" {
		t.Errorf("authorization endpoint = %q", metadata.AuthorizationEndpoint)
	}
	if metadata.TokenEndpoint != "https://authorize.mongodb.com/tokens" {
		t.Errorf("token endpoint = %q", metadata.TokenEndpoint)
	}
	if metadata.RevocationEndpoint != "https://authorize.mongodb.com/tokens/revoke" {
		t.Errorf("revocation endpoint = %q", metadata.RevocationEndpoint)
	}
	if !metadata.ClientIDMetadataDocumentSupported {
		t.Error("client_id_metadata_document_supported = false, expected true")
	}
	if metadata.AuthorizationResponseIssParameterSupported {
		t.Error("authorization_response_iss_parameter_supported = true, expected false when omitted")
	}
	if time.Until(metadata.CacheExpiry) < 3590*time.Second || time.Until(metadata.CacheExpiry) > 3610*time.Second {
		t.Errorf("metadata cache expiry = %v, expected about one hour from now", metadata.CacheExpiry)
	}
}

func TestConfig_DiscoverAuthServerFromConfiguredIssuer(t *testing.T) {
	const issuerPath = "/tenant"
	var server *httptest.Server
	server = httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %s, expected GET", r.Method)
		}
		if want := "/.well-known/oauth-authorization-server" + issuerPath; r.URL.Path != want {
			t.Errorf("path = %q, expected %q", r.URL.Path, want)
		}
		if got := r.Header.Get("Accept"); got != "application/json" {
			t.Errorf("Accept = %q, expected application/json", got)
		}
		w.Header().Set("Cache-Control", "max-age=1800")
		fmt.Fprintf(w, `{
			"issuer": %q,
			"authorization_endpoint": %q,
			"token_endpoint": %q,
			"authorization_response_iss_parameter_supported": true,
			"code_challenge_methods_supported": ["S256"]
		}`, server.URL+issuerPath, "https://auth.example.com/authorize", "https://auth.example.com/token")
	}))
	defer server.Close()

	issuerURL := server.URL + issuerPath
	c, err := NewConfigWithOptions(server.Client(), SetAuthServerURL(issuerURL))
	if err != nil {
		t.Fatalf("NewConfigWithOptions() returned error: %v", err)
	}
	metadata, resp, err := c.DiscoverAuthServer(ctx)
	if err != nil {
		t.Fatalf("DiscoverAuthServer() returned error: %v", err)
	}
	if resp == nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("response = %v, expected HTTP 200", resp)
	}
	if metadata.Issuer != issuerURL {
		t.Errorf("issuer = %q, expected %q", metadata.Issuer, issuerURL)
	}
	if metadata.AuthorizationEndpoint != "https://auth.example.com/authorize" {
		t.Errorf("authorization endpoint = %q", metadata.AuthorizationEndpoint)
	}
	if metadata.TokenEndpoint != "https://auth.example.com/token" {
		t.Errorf("token endpoint = %q", metadata.TokenEndpoint)
	}
	if time.Until(metadata.CacheExpiry) < 1790*time.Second || time.Until(metadata.CacheExpiry) > 1810*time.Second {
		t.Errorf("metadata cache expiry = %v, expected about 30 minutes from now", metadata.CacheExpiry)
	}
	if len(metadata.CodeChallengeMethodsSupported) != 1 || metadata.CodeChallengeMethodsSupported[0] != "S256" {
		t.Errorf("code challenge methods = %v, expected [S256]", metadata.CodeChallengeMethodsSupported)
	}
	if !metadata.AuthorizationResponseIssParameterSupported {
		t.Error("authorization_response_iss_parameter_supported = false, expected true")
	}
}

func TestAuthServerMetadataCacheExpiryFallbacks(t *testing.T) {
	t.Run("no cache headers", func(t *testing.T) {
		before := time.Now()
		expiry := authServerMetadataCacheExpiry(make(http.Header))
		if expiry.Before(before.Add(defaultAuthServerMetadataCacheTTL-time.Second)) || expiry.After(before.Add(defaultAuthServerMetadataCacheTTL+time.Second)) {
			t.Errorf("cache expiry = %v, expected about one week from now", expiry)
		}
	})

	t.Run("no-store", func(t *testing.T) {
		header := make(http.Header)
		header.Set("Cache-Control", "no-store")
		if expiry := authServerMetadataCacheExpiry(header); time.Since(expiry) > time.Second {
			t.Errorf("no-store cache expiry = %v, expected now", expiry)
		}
	})

	t.Run("no-store overrides max-age", func(t *testing.T) {
		header := make(http.Header)
		header.Set("Cache-Control", "max-age=3600, no-store")
		expiry := authServerMetadataCacheExpiry(header)
		if delta := time.Until(expiry); delta > time.Second || delta < -time.Second {
			t.Errorf("cache expiry = %v, expected now because no-store overrides max-age", expiry)
		}
	})

	t.Run("no-store in later header overrides max-age", func(t *testing.T) {
		header := make(http.Header)
		header.Add("Cache-Control", "max-age=3600")
		header.Add("Cache-Control", "no-store")
		expiry := authServerMetadataCacheExpiry(header)
		if delta := time.Until(expiry); delta > time.Second || delta < -time.Second {
			t.Errorf("cache expiry = %v, expected now because no-store overrides max-age", expiry)
		}
	})
}

func TestAuthServerMetadataCacheExpiry(t *testing.T) {
	t.Run("defaults to one week", func(t *testing.T) {
		before := time.Now()
		expiry := authServerMetadataCacheExpiry(make(http.Header))
		if expiry.Before(before.Add(defaultAuthServerMetadataCacheTTL-time.Second)) || expiry.After(before.Add(defaultAuthServerMetadataCacheTTL+time.Second)) {
			t.Errorf("cache expiry = %v, expected about one week from now", expiry)
		}
	})

	t.Run("no-store is immediately stale", func(t *testing.T) {
		header := make(http.Header)
		header.Set("Cache-Control", "no-store")
		if expiry := authServerMetadataCacheExpiry(header); time.Since(expiry) > time.Second {
			t.Errorf("no-store cache expiry = %v, expected now", expiry)
		}
	})
}

type authServerRoundTripper func(*http.Request) (*http.Response, error)

func (f authServerRoundTripper) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func TestConfig_DiscoverAuthServerErrors(t *testing.T) {
	t.Run("issuer mismatch", func(t *testing.T) {
		server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			fmt.Fprint(w, `{"issuer":"https://unexpected.example.com","authorization_endpoint":"https://auth.example.com/authorize","token_endpoint":"https://auth.example.com/token"}`)
		}))
		defer server.Close()

		c, _ := NewConfigWithOptions(server.Client(), SetAuthServerURL(server.URL))
		_, _, err := c.DiscoverAuthServer(ctx)
		if err == nil || !strings.Contains(err.Error(), "does not match configured issuer") {
			t.Fatalf("DiscoverAuthServer() error = %v, expected issuer mismatch", err)
		}
	})

	t.Run("server error", func(t *testing.T) {
		server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusInternalServerError)
		}))
		defer server.Close()

		c, _ := NewConfigWithOptions(server.Client(), SetAuthServerURL(server.URL))
		_, resp, err := c.DiscoverAuthServer(ctx)
		if err == nil || !strings.Contains(err.Error(), "HTTP 500") {
			t.Fatalf("DiscoverAuthServer() error = %v, expected HTTP 500", err)
		}
		if resp == nil || resp.StatusCode != http.StatusInternalServerError {
			t.Errorf("response = %v, expected HTTP 500", resp)
		}
	})
}

func TestConfig_SetAuthServerURLRejectsInvalidIssuer(t *testing.T) {
	if _, err := NewConfigWithOptions(nil, SetAuthServerURL("https://[invalid")); err == nil {
		t.Fatal("SetAuthServerURL() returned nil error for an invalid issuer")
	}
}

func TestConfig_RejectsHTTPAuthServerURLs(t *testing.T) {
	c := NewConfig(nil)
	httpIssuerURL, err := url.Parse("http://auth.example.com")
	if err != nil {
		t.Fatalf("parsing test issuer: %v", err)
	}
	c.AuthServerURL = httpIssuerURL
	if _, _, err := c.DiscoverAuthServer(ctx); err == nil || !strings.Contains(err.Error(), "HTTPS") {
		t.Fatalf("DiscoverAuthServer() error = %v, expected HTTP issuer to be rejected", err)
	}
	c.ClientID = "test-client"
	codeVerifier := GenerateVerifier()
	metadata := authServerMetadataForConfig(
		c,
		"https://auth.example.com/authorize",
		"https://auth.example.com/tokens",
		"",
	)
	if _, err := c.AuthorizationURL(metadata, "http://127.0.0.1/callback", "state", codeVerifier); err == nil || !strings.Contains(err.Error(), "HTTPS") {
		t.Errorf("AuthorizationURL() error = %v, expected HTTP issuer to be rejected", err)
	}

	if _, err := NewConfigWithOptions(nil, SetAuthServerURL("http://auth.example.com")); err == nil || !strings.Contains(err.Error(), "HTTPS") {
		t.Errorf("SetAuthServerURL() error = %v, expected HTTP issuer to be rejected", err)
	}
}

func TestConfig_RejectsHTTPAuthorizationServerEndpoints(t *testing.T) {
	c, err := NewConfigWithOptions(nil, SetClientID("test-client"))
	if err != nil {
		t.Fatalf("NewConfigWithOptions() returned error: %v", err)
	}
	codeVerifier := GenerateVerifier()
	metadata := authServerMetadataForConfig(
		c,
		"http://auth.example.com/authorize",
		"http://auth.example.com/tokens",
		"http://auth.example.com/tokens/revoke",
	)

	if _, err := c.AuthorizationURL(metadata, "http://127.0.0.1/callback", "state", codeVerifier); err == nil || !strings.Contains(err.Error(), "HTTPS") {
		t.Errorf("AuthorizationURL() error = %v, expected HTTP endpoint to be rejected", err)
	}
	if _, _, err := c.ExchangeCode(ctx, metadata, "code", "http://127.0.0.1/callback", codeVerifier); err == nil || !strings.Contains(err.Error(), "HTTPS") {
		t.Errorf("ExchangeCode() error = %v, expected HTTP endpoint to be rejected", err)
	}
	if _, _, err := c.RefreshAccessToken(ctx, metadata, "refresh-token"); err == nil || !strings.Contains(err.Error(), "HTTPS") {
		t.Errorf("RefreshAccessToken() error = %v, expected HTTP endpoint to be rejected", err)
	}
	if _, err := c.RevokeAuthServerToken(ctx, metadata, "refresh-token", "refresh_token"); err == nil || !strings.Contains(err.Error(), "HTTPS") {
		t.Errorf("RevokeAuthServerToken() error = %v, expected HTTP endpoint to be rejected", err)
	}
}

func TestConfig_AuthorizationURL(t *testing.T) {
	c, err := NewConfigWithOptions(nil,
		SetClientID("test-client"),
		SetScopes([]string{"atlas", "openid"}),
	)
	if err != nil {
		t.Fatalf("NewConfigWithOptions() returned error: %v", err)
	}

	codeVerifier := GenerateVerifier()
	metadata := authServerMetadataForConfig(c,
		"https://auth.example.com/authorize?tenant=atlas",
		"https://auth.example.com/token",
		"https://auth.example.com/revoke",
	)
	got, err := c.AuthorizationURL(
		metadata,
		"http://127.0.0.1:1234/callback",
		"test-state",
		codeVerifier,
	)
	if err != nil {
		t.Fatalf("AuthorizationURL() returned error: %v", err)
	}

	u, err := url.Parse(got)
	if err != nil {
		t.Fatalf("AuthorizationURL() returned invalid URL %q: %v", got, err)
	}
	hash := sha256.Sum256([]byte(codeVerifier))
	wantChallenge := base64.RawURLEncoding.EncodeToString(hash[:])
	want := map[string]string{
		"tenant":                "atlas",
		"response_type":         "code",
		"client_id":             "test-client",
		"redirect_uri":          "http://127.0.0.1:1234/callback",
		"scope":                 "atlas openid",
		"state":                 "test-state",
		"code_challenge":        wantChallenge,
		"code_challenge_method": "S256",
	}
	for key, value := range want {
		if got := u.Query().Get(key); got != value {
			t.Errorf("query[%q] = %q, expected %q", key, got, value)
		}
	}
}

func TestConfig_AuthorizationURLRequiresStateAndPKCE(t *testing.T) {
	c, _ := NewConfigWithOptions(nil, SetClientID("test-client"))
	metadata := authServerMetadataForConfig(c,
		"https://auth.example.com/authorize",
		"https://auth.example.com/token",
		"https://auth.example.com/revoke",
	)
	codeVerifier := GenerateVerifier()

	for _, test := range []struct {
		name         string
		state        string
		codeVerifier string
	}{
		{name: "missing state", state: "", codeVerifier: codeVerifier},
		{name: "missing verifier", state: "state", codeVerifier: ""},
	} {
		t.Run(test.name, func(t *testing.T) {
			_, err := c.AuthorizationURL(metadata, "http://127.0.0.1/callback", test.state, test.codeVerifier)
			if err == nil {
				t.Fatal("AuthorizationURL() returned nil error")
			}
		})
	}
}

func TestConfig_AuthorizationURLRejectsMetadataFromDifferentIssuer(t *testing.T) {
	c, _ := NewConfigWithOptions(nil, SetClientID("test-client"))
	codeVerifier := GenerateVerifier()
	metadata := authServerMetadataForConfig(
		c,
		"https://auth.example.com/authorize",
		"https://auth.example.com/tokens",
		"",
	)
	metadata.Issuer = "https://other.example.com"
	if _, err := c.AuthorizationURL(metadata, "http://127.0.0.1/callback", "state", codeVerifier); err == nil || !strings.Contains(err.Error(), "does not match configured issuer") {
		t.Fatalf("AuthorizationURL() error = %v, expected issuer mismatch", err)
	}
}

func TestConfig_ExchangeCode(t *testing.T) {
	var gotForm url.Values
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, expected POST", r.Method)
		}
		if got := r.Header.Get("Content-Type"); got != "application/x-www-form-urlencoded" {
			t.Errorf("Content-Type = %q", got)
		}
		if got := r.Header.Get("Accept"); got != "application/json" {
			t.Errorf("Accept = %q", got)
		}
		r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
		if err := r.ParseForm(); err != nil {
			t.Errorf("ParseForm() returned error: %v", err)
		}
		gotForm = r.PostForm
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"access_token":"access-token","refresh_token":"refresh-token","scope":"atlas","id_token":"id-token","token_type":"Bearer","expires_in":3600}`)
	}))
	defer server.Close()

	c, err := NewConfigWithOptions(server.Client(), SetClientID("test-client"), SetAuthServerURL(server.URL), SetWithRaw())
	if err != nil {
		t.Fatalf("NewConfigWithOptions() returned error: %v", err)
	}
	metadata := authServerMetadataForConfig(c, server.URL+"/authorize", server.URL, server.URL+"/revoke")
	before := time.Now()
	token, resp, err := c.ExchangeCode(ctx, metadata, "authorization-code", "http://127.0.0.1/callback", "code-verifier")
	if err != nil {
		t.Fatalf("ExchangeCode() returned error: %v", err)
	}
	if resp == nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("response = %v, expected HTTP 200", resp)
	}
	if !strings.Contains(string(resp.Raw), `"access_token":"access-token"`) {
		t.Errorf("raw response = %q, expected token response body", resp.Raw)
	}
	if token.AccessToken != "access-token" || token.RefreshToken != "refresh-token" || token.IDToken != "id-token" {
		t.Errorf("token = %+v", token)
	}
	if token.Expiry.Before(before.Add(3590*time.Second)) || token.Expiry.After(before.Add(3610*time.Second)) {
		t.Errorf("token expiry %v outside expected range", token.Expiry)
	}
	wantForm := map[string]string{
		"grant_type":    "authorization_code",
		"code":          "authorization-code",
		"redirect_uri":  "http://127.0.0.1/callback",
		"client_id":     "test-client",
		"code_verifier": "code-verifier",
	}
	for key, value := range wantForm {
		if got := gotForm.Get(key); got != value {
			t.Errorf("form[%q] = %q, expected %q", key, got, value)
		}
	}
}

func TestConfig_ExchangeCodeErrorResponse(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprint(w, `{"error":"invalid_grant","error_description":"authorization code expired","error_uri":"https://auth.example.com/errors"}`)
	}))
	defer server.Close()

	c, _ := NewConfigWithOptions(server.Client(), SetClientID("test-client"), SetAuthServerURL(server.URL))
	metadata := authServerMetadataForConfig(c, server.URL+"/authorize", server.URL, server.URL+"/revoke")
	_, resp, err := c.ExchangeCode(ctx, metadata, "expired-code", "http://127.0.0.1/callback", "verifier")
	if err == nil {
		t.Fatal("ExchangeCode() returned nil error for OAuth error response")
	}
	if resp == nil || resp.StatusCode != http.StatusBadRequest {
		t.Errorf("response = %v, expected HTTP 400", resp)
	}
	var oauthErr *OAuthError
	if !errors.As(err, &oauthErr) {
		t.Fatalf("error type = %T, expected *OAuthError", err)
	}
	if oauthErr.Operation != "token exchange" || oauthErr.ErrorCode != "invalid_grant" || oauthErr.ErrorDescription != "authorization code expired" || oauthErr.ErrorURI != "https://auth.example.com/errors" {
		t.Errorf("OAuthError = %+v", oauthErr)
	}
	for _, want := range []string{"invalid_grant", "authorization code expired", "https://auth.example.com/errors"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q does not include %q", err, want)
		}
	}
}

func TestConfig_ExchangeCodeUnexpectedErrorResponse(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
		fmt.Fprint(w, "upstream unavailable")
	}))
	defer server.Close()

	c, _ := NewConfigWithOptions(server.Client(), SetClientID("test-client"), SetAuthServerURL(server.URL))
	metadata := authServerMetadataForConfig(c, server.URL+"/authorize", server.URL, server.URL+"/revoke")
	_, _, err := c.ExchangeCode(ctx, metadata, "authorization-code", "http://127.0.0.1/callback", "verifier")
	if err == nil || !strings.Contains(err.Error(), "HTTP 502") {
		t.Fatalf("ExchangeCode() error = %v, expected HTTP 502 error", err)
	}
	var oauthErr *OAuthError
	if errors.As(err, &oauthErr) {
		t.Errorf("error = %T, expected generic status error", err)
	}
}

func TestConfig_ExchangeCodeDoesNotFollowRedirects(t *testing.T) {
	var redirected atomic.Bool
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/redirected" {
			redirected.Store(true)
			fmt.Fprint(w, `{"access_token":"unexpected"}`)
			return
		}
		http.Redirect(w, r, "/redirected", http.StatusTemporaryRedirect)
	}))
	defer server.Close()

	c, err := NewConfigWithOptions(server.Client(), SetClientID("test-client"), SetAuthServerURL(server.URL))
	if err != nil {
		t.Fatalf("NewConfigWithOptions() returned error: %v", err)
	}
	metadata := authServerMetadataForConfig(c, server.URL+"/authorize", server.URL+"/token", server.URL+"/revoke")
	_, resp, err := c.ExchangeCode(ctx, metadata, "authorization-code", "http://127.0.0.1/callback", "secret-verifier")
	if err == nil {
		t.Fatal("ExchangeCode() followed a redirect from the token endpoint")
	}
	if resp == nil || resp.StatusCode != http.StatusTemporaryRedirect {
		t.Errorf("response = %v, expected HTTP 307", resp)
	}
	if redirected.Load() {
		t.Error("OAuth token request body was replayed to the redirect target")
	}
}

func TestTokenFromOAuth2RequiresAccessTokenAndExpiry(t *testing.T) {
	for _, test := range []struct {
		name  string
		token *oauth2.Token
	}{
		{name: "nil token"},
		{name: "missing access token", token: &oauth2.Token{ExpiresIn: 3600}},
		{name: "missing expiry", token: &oauth2.Token{AccessToken: "at"}},
		{name: "zero expiry", token: &oauth2.Token{AccessToken: "at", ExpiresIn: 0}},
		{name: "negative expiry", token: &oauth2.Token{AccessToken: "at", ExpiresIn: -1}},
	} {
		t.Run(test.name, func(t *testing.T) {
			if _, err := tokenFromOAuth2(test.token, "test exchange"); err == nil {
				t.Fatal("tokenFromOAuth2() returned nil error for an incomplete token")
			}
		})
	}
}

func TestConfig_RefreshAccessToken(t *testing.T) {
	var gotForm url.Values
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, expected POST", r.Method)
		}
		if got := r.Header.Get("Content-Type"); got != "application/x-www-form-urlencoded" {
			t.Errorf("Content-Type = %q", got)
		}
		r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
		if err := r.ParseForm(); err != nil {
			t.Errorf("ParseForm() returned error: %v", err)
		}
		gotForm = r.PostForm
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"access_token":"new-access-token","refresh_token":"rotated-refresh-token","token_type":"Bearer","expires_in":1800}`)
	}))
	defer server.Close()

	c, err := NewConfigWithOptions(server.Client(), SetClientID("test-client"), SetAuthServerURL(server.URL))
	if err != nil {
		t.Fatalf("NewConfigWithOptions() returned error: %v", err)
	}
	metadata := authServerMetadataForConfig(c, server.URL+"/authorize", server.URL, server.URL+"/revoke")
	before := time.Now()
	token, resp, err := c.RefreshAccessToken(ctx, metadata, "old-refresh-token")
	if err != nil {
		t.Fatalf("RefreshAccessToken() returned error: %v", err)
	}
	if resp == nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("response = %v, expected HTTP 200", resp)
	}
	if token.AccessToken != "new-access-token" || token.RefreshToken != "rotated-refresh-token" || token.TokenType != "Bearer" {
		t.Errorf("token = %+v", token)
	}
	if token.Expiry.Before(before.Add(1790*time.Second)) || token.Expiry.After(before.Add(1810*time.Second)) {
		t.Errorf("token expiry %v outside expected range", token.Expiry)
	}
	wantForm := map[string]string{
		"grant_type":    "refresh_token",
		"client_id":     "test-client",
		"refresh_token": "old-refresh-token",
	}
	for key, value := range wantForm {
		if got := gotForm.Get(key); got != value {
			t.Errorf("form[%q] = %q, expected %q", key, got, value)
		}
	}
}

func TestConfig_RefreshAccessTokenRetainsRefreshTokenWhenNotRotated(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"access_token":"new-access-token","token_type":"Bearer","expires_in":1800}`)
	}))
	defer server.Close()

	c, _ := NewConfigWithOptions(server.Client(), SetClientID("test-client"), SetAuthServerURL(server.URL))
	metadata := authServerMetadataForConfig(c, server.URL+"/authorize", server.URL, server.URL+"/revoke")
	token, _, err := c.RefreshAccessToken(ctx, metadata, "existing-refresh-token")
	if err != nil {
		t.Fatalf("RefreshAccessToken() returned error: %v", err)
	}
	if token.RefreshToken != "existing-refresh-token" {
		t.Errorf("refresh token = %q, expected existing refresh token to be retained", token.RefreshToken)
	}
}

func TestConfig_RefreshAccessTokenErrorResponse(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprint(w, `{"error":"invalid_grant","error_description":"refresh token expired"}`)
	}))
	defer server.Close()

	c, _ := NewConfigWithOptions(server.Client(), SetClientID("test-client"), SetAuthServerURL(server.URL))
	metadata := authServerMetadataForConfig(c, server.URL+"/authorize", server.URL, server.URL+"/revoke")
	_, resp, err := c.RefreshAccessToken(ctx, metadata, "expired-refresh-token")
	if err == nil {
		t.Fatal("RefreshAccessToken() returned nil error for OAuth error response")
	}
	if resp == nil || resp.StatusCode != http.StatusBadRequest {
		t.Errorf("response = %v, expected HTTP 400", resp)
	}
	var oauthErr *OAuthError
	if !errors.As(err, &oauthErr) {
		t.Fatalf("error type = %T, expected *OAuthError", err)
	}
	if oauthErr.Operation != "token refresh" || oauthErr.ErrorCode != "invalid_grant" || oauthErr.ErrorDescription != "refresh token expired" {
		t.Errorf("OAuthError = %+v", oauthErr)
	}
}

func TestConfig_RevokeAuthServerToken(t *testing.T) {
	var gotForm url.Values
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, expected POST", r.Method)
		}
		r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
		if err := r.ParseForm(); err != nil {
			t.Errorf("ParseForm() returned error: %v", err)
		}
		gotForm = r.PostForm
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	c, err := NewConfigWithOptions(server.Client(), SetClientID("test-client"), SetAuthServerURL(server.URL))
	if err != nil {
		t.Fatalf("NewConfigWithOptions() returned error: %v", err)
	}
	metadata := authServerMetadataForConfig(c, server.URL+"/authorize", server.URL+"/token", server.URL)
	resp, err := c.RevokeAuthServerToken(ctx, metadata, "refresh-token", "refresh_token")
	if err != nil {
		t.Fatalf("RevokeAuthServerToken() returned error: %v", err)
	}
	if resp == nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("response = %v, expected HTTP 200", resp)
	}
	wantForm := map[string]string{
		"client_id":       "test-client",
		"token":           "refresh-token",
		"token_type_hint": "refresh_token",
	}
	for key, value := range wantForm {
		if got := gotForm.Get(key); got != value {
			t.Errorf("form[%q] = %q, expected %q", key, got, value)
		}
	}
}

func TestConfig_RevokeAuthServerTokenErrorResponse(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprint(w, `{"error":"invalid_request","error_description":"token is required"}`)
	}))
	defer server.Close()

	c, _ := NewConfigWithOptions(server.Client(), SetClientID("test-client"), SetAuthServerURL(server.URL))
	metadata := authServerMetadataForConfig(c, server.URL+"/authorize", server.URL+"/token", server.URL)
	resp, err := c.RevokeAuthServerToken(ctx, metadata, "refresh-token", "refresh_token")
	if err == nil {
		t.Fatal("RevokeAuthServerToken() returned nil error for OAuth error response")
	}
	if resp == nil || resp.StatusCode != http.StatusBadRequest {
		t.Errorf("response = %v, expected HTTP 400", resp)
	}
	var oauthErr *OAuthError
	if !errors.As(err, &oauthErr) {
		t.Fatalf("error type = %T, expected *OAuthError", err)
	}
	if oauthErr.Operation != "token revocation" || oauthErr.ErrorCode != "invalid_request" || oauthErr.ErrorDescription != "token is required" {
		t.Errorf("OAuthError = %+v", oauthErr)
	}
}

func TestConfig_ExchangeToken(t *testing.T) {
	for _, test := range []struct {
		name     string
		resource string
	}{
		{name: "without resource"},
		{name: "with resource", resource: "https://api.example.com/api/private"},
	} {
		t.Run(test.name, func(t *testing.T) {
			var gotForm url.Values
			server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodPost {
					t.Errorf("method = %s, expected POST", r.Method)
				}
				if got := r.Header.Get("Content-Type"); got != "application/x-www-form-urlencoded" {
					t.Errorf("Content-Type = %q", got)
				}
				if got := r.Header.Get("Accept"); got != "application/json" {
					t.Errorf("Accept = %q", got)
				}
				if _, _, ok := r.BasicAuth(); ok {
					t.Error("request carries client authentication, expected a public client")
				}
				r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
				if err := r.ParseForm(); err != nil {
					t.Errorf("ParseForm() returned error: %v", err)
				}
				gotForm = r.PostForm
				w.Header().Set("Content-Type", "application/json")
				fmt.Fprint(w, `{"access_token":"exchanged-token","issued_token_type":"urn:ietf:params:oauth:token-type:access_token","token_type":"Bearer","expires_in":900,"scope":"atlas"}`)
			}))
			defer server.Close()

			c, err := NewConfigWithOptions(server.Client(), SetClientID("test-client"), SetAuthServerURL(server.URL), SetWithRaw())
			if err != nil {
				t.Fatalf("NewConfigWithOptions() returned error: %v", err)
			}
			metadata := authServerMetadataForConfig(c, server.URL+"/authorize", server.URL+"/token", server.URL+"/revoke")
			before := time.Now()
			token, resp, err := c.ExchangeToken(ctx, metadata, TokenExchangeRequest{SubjectToken: "subject-token", Resource: test.resource})
			if err != nil {
				t.Fatalf("ExchangeToken() returned error: %v", err)
			}
			if resp == nil || resp.StatusCode != http.StatusOK {
				t.Fatalf("response = %v, expected HTTP 200", resp)
			}
			if !strings.Contains(string(resp.Raw), `"access_token":"exchanged-token"`) {
				t.Errorf("raw response = %q, expected token response body", resp.Raw)
			}
			if token.AccessToken != "exchanged-token" || token.IssuedTokenType != TokenTypeAccessToken || token.TokenType != "Bearer" || token.Scope != "atlas" || token.ExpiresIn != 900 {
				t.Errorf("token = %+v", token)
			}
			if token.RefreshToken != "" {
				t.Errorf("refresh token = %q, expected none", token.RefreshToken)
			}
			if token.Expiry.Before(before.Add(890*time.Second)) || token.Expiry.After(before.Add(910*time.Second)) {
				t.Errorf("token expiry %v outside expected range", token.Expiry)
			}

			wantForm := url.Values{
				"grant_type":           {"urn:ietf:params:oauth:grant-type:token-exchange"},
				"client_id":            {"test-client"},
				"subject_token":        {"subject-token"},
				"subject_token_type":   {"urn:ietf:params:oauth:token-type:access_token"},
				"requested_token_type": {"urn:ietf:params:oauth:token-type:access_token"},
			}
			if test.resource != "" {
				wantForm.Set("resource", test.resource)
			}
			if got, want := gotForm.Encode(), wantForm.Encode(); got != want {
				t.Errorf("form = %q, expected %q", got, want)
			}
			if _, ok := gotForm["resource"]; ok != (test.resource != "") {
				t.Errorf("resource present = %v, expected %v", ok, test.resource != "")
			}
		})
	}
}

func TestConfig_ExchangeTokenResponseValidation(t *testing.T) {
	for _, test := range []struct {
		name       string
		body       string
		wantErr    string
		wantExpiry bool
	}{
		{name: "missing access token", body: `{"issued_token_type":"urn:ietf:params:oauth:token-type:access_token","token_type":"Bearer","expires_in":900}`, wantErr: "access_token is missing"},
		{name: "missing issued token type", body: `{"access_token":"at","token_type":"Bearer","expires_in":900}`, wantErr: "issued_token_type is missing"},
		{name: "negative expiry", body: `{"access_token":"at","issued_token_type":"urn:ietf:params:oauth:token-type:access_token","token_type":"Bearer","expires_in":-1}`, wantErr: "expires_in"},
		{name: "malformed json", body: `{`, wantErr: "decoding OAuth token exchange response"},
		{name: "expiry omitted", body: `{"access_token":"at","issued_token_type":"urn:ietf:params:oauth:token-type:access_token","token_type":"Bearer"}`},
	} {
		t.Run(test.name, func(t *testing.T) {
			server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				fmt.Fprint(w, test.body)
			}))
			defer server.Close()

			c, _ := NewConfigWithOptions(server.Client(), SetClientID("test-client"), SetAuthServerURL(server.URL))
			metadata := authServerMetadataForConfig(c, server.URL+"/authorize", server.URL+"/token", server.URL+"/revoke")
			token, _, err := c.ExchangeToken(ctx, metadata, TokenExchangeRequest{SubjectToken: "subject-token"})
			if test.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), test.wantErr) {
					t.Fatalf("ExchangeToken() error = %v, expected %q", err, test.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("ExchangeToken() returned error: %v", err)
			}
			if !token.Expiry.IsZero() {
				t.Errorf("token expiry = %v, expected zero when expires_in is omitted", token.Expiry)
			}
		})
	}
}

func TestConfig_ExchangeTokenErrorResponse(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprint(w, `{"error":"invalid_target","error_description":"unknown resource","error_uri":"https://auth.example.com/errors"}`)
	}))
	defer server.Close()

	c, _ := NewConfigWithOptions(server.Client(), SetClientID("test-client"), SetAuthServerURL(server.URL))
	metadata := authServerMetadataForConfig(c, server.URL+"/authorize", server.URL+"/token", server.URL+"/revoke")
	_, resp, err := c.ExchangeToken(ctx, metadata, TokenExchangeRequest{SubjectToken: "subject-token", Resource: "https://unknown.example.com"})
	if err == nil {
		t.Fatal("ExchangeToken() returned nil error for OAuth error response")
	}
	if resp == nil || resp.StatusCode != http.StatusBadRequest {
		t.Errorf("response = %v, expected HTTP 400", resp)
	}
	var oauthErr *OAuthError
	if !errors.As(err, &oauthErr) {
		t.Fatalf("error type = %T, expected *OAuthError", err)
	}
	if oauthErr.Operation != "token exchange" || oauthErr.ErrorCode != "invalid_target" || oauthErr.ErrorDescription != "unknown resource" || oauthErr.ErrorURI != "https://auth.example.com/errors" {
		t.Errorf("OAuthError = %+v", oauthErr)
	}
}

func TestConfig_ExchangeTokenRequiresInputs(t *testing.T) {
	var requests atomic.Int32
	server := httptest.NewTLSServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		requests.Add(1)
	}))
	defer server.Close()

	withClient, _ := NewConfigWithOptions(server.Client(), SetClientID("test-client"), SetAuthServerURL(server.URL))
	withoutClient, _ := NewConfigWithOptions(server.Client(), SetAuthServerURL(server.URL))
	withoutClient.ClientID = ""
	validMetadata := authServerMetadataForConfig(withClient, server.URL+"/authorize", server.URL+"/token", server.URL+"/revoke")
	wrongIssuer := authServerMetadataForConfig(withClient, server.URL+"/authorize", server.URL+"/token", server.URL+"/revoke")
	wrongIssuer.Issuer = "https://other.example.com"
	httpTokenEndpoint := authServerMetadataForConfig(withClient, server.URL+"/authorize", "http://auth.example.com/token", server.URL+"/revoke")

	for _, test := range []struct {
		name     string
		config   *Config
		metadata *AuthServerMetadata
		request  TokenExchangeRequest
		wantErr  string
	}{
		{name: "missing subject token", config: withClient, metadata: validMetadata, wantErr: "subject token is required"},
		{name: "missing client ID", config: withoutClient, metadata: validMetadata, request: TokenExchangeRequest{SubjectToken: "st"}, wantErr: "client ID is not configured"},
		{name: "nil metadata", config: withClient, request: TokenExchangeRequest{SubjectToken: "st"}, wantErr: "metadata is required"},
		{name: "issuer mismatch", config: withClient, metadata: wrongIssuer, request: TokenExchangeRequest{SubjectToken: "st"}, wantErr: "does not match configured issuer"},
		{name: "non-HTTPS token endpoint", config: withClient, metadata: httpTokenEndpoint, request: TokenExchangeRequest{SubjectToken: "st"}, wantErr: "HTTPS"},
	} {
		t.Run(test.name, func(t *testing.T) {
			_, resp, err := test.config.ExchangeToken(ctx, test.metadata, test.request)
			if err == nil || !strings.Contains(err.Error(), test.wantErr) {
				t.Fatalf("ExchangeToken() error = %v, expected %q", err, test.wantErr)
			}
			if resp != nil {
				t.Errorf("response = %v, expected nil", resp)
			}
		})
	}
	if n := requests.Load(); n != 0 {
		t.Errorf("token endpoint received %d requests, expected none", n)
	}
}

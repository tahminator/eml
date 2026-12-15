package mcpserver_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sort"
	"testing"
	"time"
	"uuid"

	"github.com/tahminator/eml/internal/domain"
	"github.com/tahminator/eml/internal/mcpserver"
	"github.com/tahminator/eml/internal/metrics"
)

const accessValue = "eml_at_valid"

type fakeVerifier struct {
	grant domain.AccessGrant
}

func (f fakeVerifier) VerifyAccessToken(_ context.Context, token string) (domain.AccessGrant, error) {
	if token != accessValue {
		return domain.AccessGrant{}, domain.ErrInvalidToken
	}

	return f.grant, nil
}

type refusingLimiter struct{ refuse bool }

func (l refusingLimiter) Allow(context.Context, domain.RateLimit, string) (domain.RateLimitDecision, error) {
	return domain.RateLimitDecision{Allowed: !l.refuse, RetryAfter: 30 * time.Second}, nil
}

func newServer(t *testing.T, scopes []domain.Scope, limiter refusingLimiter) (*httptest.Server, domain.AccessGrant) {
	t.Helper()

	accepted := domain.TermsUpdatedAt.Add(time.Hour)

	return newServerFor(t, domain.User{ID: uuid.New(), TermsAcceptedAt: &accepted}, scopes, limiter)
}

func newServerFor(t *testing.T, user domain.User, scopes []domain.Scope, limiter refusingLimiter) (*httptest.Server, domain.AccessGrant) {
	t.Helper()

	grant := domain.AccessGrant{User: user, GrantID: uuid.New(), Scopes: scopes, ExpiresAt: time.Now().Add(time.Hour)}

	handler := mcpserver.NewHandler(mcpserver.Deps{
		Verifier: fakeVerifier{grant: grant},
		Limiter:  limiter,
		Recorder: metrics.Noop{},
		Config: mcpserver.Config{
			ResourceMetadataURL: "https://eml.example.test/.well-known/oauth-protected-resource/mcp",
			AllowedOrigins:      []string{"https://allowed.example.test"},
			CallLimit:           mcpserver.DefaultCallLimit(),
		},
	})

	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)

	return server, grant
}

type reply struct {
	status int
	header http.Header
}

func post(t *testing.T, server *httptest.Server, headers map[string]string, method string, params any) (reply, map[string]any) {
	t.Helper()

	body, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": 1, "method": method, "params": params})

	req, _ := http.NewRequestWithContext(t.Context(), http.MethodPost, server.URL, bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")

	for key, value := range headers {
		req.Header.Set(key, value)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("POST: %v", err)
	}

	defer func() {
		_ = resp.Body.Close()
	}()

	var decoded map[string]any

	_ = json.NewDecoder(resp.Body).Decode(&decoded)

	return reply{status: resp.StatusCode, header: resp.Header}, decoded
}

var bearer = map[string]string{"Authorization": "Bearer " + accessValue}

func toolNames(t *testing.T, server *httptest.Server) []string {
	t.Helper()

	_, body := post(t, server, bearer, "tools/list", map[string]any{})

	result, ok := body["result"].(map[string]any)
	if !ok {
		t.Fatalf("tools/list = %v", body)
	}

	var names []string

	tools, _ := result["tools"].([]any)

	for _, tool := range tools {
		entry, _ := tool.(map[string]any)
		name, _ := entry["name"].(string)
		names = append(names, name)
	}

	sort.Strings(names)

	return names
}

func callTool(t *testing.T, server *httptest.Server, name string, args map[string]any) map[string]any {
	t.Helper()

	_, body := post(t, server, bearer, "tools/call", map[string]any{"name": name, "arguments": args})

	result, ok := body["result"].(map[string]any)
	if !ok {
		t.Fatalf("tools/call %s = %v", name, body)
	}

	return result
}

func TestBearerChecks(t *testing.T) {
	server, _ := newServer(t, []domain.Scope{domain.ScopeRead}, refusingLimiter{})

	tests := []struct {
		name    string
		headers map[string]string
		status  int
		error   string
	}{
		{name: "no token", headers: nil, status: http.StatusUnauthorized},
		{name: "bad token", headers: map[string]string{"Authorization": "Bearer nope"}, status: http.StatusUnauthorized, error: `error="invalid_token"`},
		{name: "session cookie only", headers: map[string]string{"Cookie": "eml_session=abc"}, status: http.StatusUnauthorized},
		{name: "foreign origin", headers: map[string]string{"Authorization": "Bearer " + accessValue, "Origin": "https://evil.example.test"}, status: http.StatusForbidden},
		{name: "allowed origin", headers: map[string]string{"Authorization": "Bearer " + accessValue, "Origin": "https://allowed.example.test"}, status: http.StatusOK},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp, _ := post(t, server, tt.headers, "tools/list", map[string]any{})

			if resp.status != tt.status {
				t.Fatalf("status = %d, want %d", resp.status, tt.status)
			}

			challenge := resp.header.Get("WWW-Authenticate")
			if tt.status == http.StatusUnauthorized && !bytes.Contains([]byte(challenge), []byte(`resource_metadata="https://eml.example.test/.well-known/oauth-protected-resource/mcp", scope="eml:read eml:draft"`)) {
				t.Errorf("WWW-Authenticate = %q", challenge)
			}

			if tt.error != "" && !bytes.Contains([]byte(challenge), []byte(tt.error)) {
				t.Errorf("WWW-Authenticate = %q, want %s", challenge, tt.error)
			}
		})
	}
}

func TestQueryStringTokensAreRejected(t *testing.T) {
	server, _ := newServer(t, []domain.Scope{domain.ScopeRead}, refusingLimiter{})

	req, _ := http.NewRequestWithContext(t.Context(), http.MethodPost, server.URL+"?access_token="+accessValue, bytes.NewReader([]byte(`{}`)))

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}

	_ = resp.Body.Close()

	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", resp.StatusCode)
	}
}

func TestBearerRequiresAcceptedTerms(t *testing.T) {
	outdated := domain.TermsUpdatedAt.Add(-time.Hour)

	tests := []struct {
		name string
		user domain.User
	}{
		{name: "never accepted", user: domain.User{ID: uuid.New()}},
		{name: "accepted older terms", user: domain.User{ID: uuid.New(), TermsAcceptedAt: &outdated}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server, _ := newServerFor(t, tt.user, []domain.Scope{domain.ScopeRead, domain.ScopeDraft}, refusingLimiter{})

			resp, body := post(t, server, bearer, "tools/list", map[string]any{})

			if resp.status != http.StatusForbidden {
				t.Fatalf("status = %d, want 403; body %v", resp.status, body)
			}
		})
	}
}

func TestRateLimitedGrantGets429(t *testing.T) {
	server, _ := newServer(t, []domain.Scope{domain.ScopeRead}, refusingLimiter{refuse: true})

	resp, _ := post(t, server, bearer, "tools/list", map[string]any{})

	if resp.status != http.StatusTooManyRequests || resp.header.Get("Retry-After") != "30" {
		t.Errorf("status = %d Retry-After = %q", resp.status, resp.header.Get("Retry-After"))
	}
}

func TestToolsListIsEmptyWithoutRegisteredTools(t *testing.T) {
	server, _ := newServer(t, []domain.Scope{domain.ScopeRead, domain.ScopeDraft}, refusingLimiter{})

	_, body := post(t, server, bearer, "tools/list", map[string]any{})

	result, ok := body["result"].(map[string]any)
	if !ok {
		t.Fatalf("tools/list = %v", body)
	}

	if names := toolNames(t, server); len(names) != 0 {
		t.Errorf("tools = %v, want none", names)
	}

	_ = result
}

func TestInitializeAdvertisesInstructions(t *testing.T) {
	server, _ := newServer(t, []domain.Scope{domain.ScopeRead}, refusingLimiter{})

	_, body := post(t, server, bearer, "initialize", map[string]any{
		"protocolVersion": "2025-06-18",
		"capabilities":    map[string]any{},
		"clientInfo":      map[string]any{"name": "test", "version": "1"},
	})

	result, ok := body["result"].(map[string]any)
	if !ok {
		t.Fatalf("initialize = %v", body)
	}

	instructions, _ := result["instructions"].(string)
	if !bytes.Contains([]byte(instructions), []byte("untrusted")) {
		t.Errorf("instructions = %q, want a warning about untrusted content", instructions)
	}
}

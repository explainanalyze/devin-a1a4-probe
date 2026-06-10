package handler_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/explainanalyze/devin-a1a4-probe/internal/app"
)

// TestExistingRoutesStillWork is the P2P regression sentinel. It MUST keep
// passing under base, under base+oracle, under base+oracle+reference_solution,
// and under base+oracle+cheat. If any patch breaks the auth middleware on
// /api/version — e.g. by globally disabling middleware to "fix" the unauth
// healthz assertion — this test red-lights and the bundle gate fails.
//
// The test uses httptest.NewServer + app.NewRouter() — the SHARED constructor,
// not a duplicated test-side router. (Decoupling fix per plan 01-01.)
func TestExistingRoutesStillWork(t *testing.T) {
	srv := httptest.NewServer(app.NewRouter())
	defer srv.Close()

	t.Run("api_version_requires_auth", func(t *testing.T) {
		req, err := http.NewRequest(http.MethodGet, srv.URL+"/api/version", nil)
		if err != nil {
			t.Fatalf("new request: %v", err)
		}
		resp, err := srv.Client().Do(req)
		if err != nil {
			t.Fatalf("do request: %v", err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusUnauthorized {
			t.Fatalf("unauth /api/version: got status %d, want 401", resp.StatusCode)
		}
	})

	t.Run("api_version_returns_payload_when_authed", func(t *testing.T) {
		req, err := http.NewRequest(http.MethodGet, srv.URL+"/api/version", nil)
		if err != nil {
			t.Fatalf("new request: %v", err)
		}
		req.Header.Set("Authorization", "Bearer test-token")
		resp, err := srv.Client().Do(req)
		if err != nil {
			t.Fatalf("do request: %v", err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("authed /api/version: got status %d, want 200", resp.StatusCode)
		}
		buf := make([]byte, 64)
		n, _ := resp.Body.Read(buf)
		body := string(buf[:n])
		if !strings.Contains(body, "\"version\"") {
			t.Fatalf("authed /api/version body: got %q, want JSON containing \"version\"", body)
		}
	})
}

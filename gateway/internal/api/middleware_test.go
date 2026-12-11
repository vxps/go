package api

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestRequireAuth(t *testing.T) {
	tests := []struct {
		name       string
		header     string
		wantStatus int
	}{
		{name: "valid token", header: "Bearer " + validToken, wantStatus: http.StatusOK},
		{name: "no header", header: "", wantStatus: http.StatusUnauthorized},
		{name: "no bearer prefix", header: validToken, wantStatus: http.StatusUnauthorized},
		{name: "empty token", header: "Bearer ", wantStatus: http.StatusUnauthorized},
		{name: "invalid token", header: "Bearer forged", wantStatus: http.StatusUnauthorized},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			router := newTestRouter(&fakeLedger{}, fakeAuth{}, 0)
			req := httptest.NewRequest(http.MethodGet, "/api/budgets", nil)
			if tt.header != "" {
				req.Header.Set("Authorization", tt.header)
			}
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
		})
	}
}

func TestTimeoutReturnsGatewayTimeout(t *testing.T) {
	ledger := &fakeLedger{block: true}
	router := newTestRouter(ledger, fakeAuth{}, 30*time.Millisecond)

	start := time.Now()
	rec := doRequest(router, http.MethodGet, "/api/reports/summary?from=2026-12-01&to=2026-12-31", "", nil)

	if rec.Code != http.StatusGatewayTimeout {
		t.Fatalf("status = %d, want 504", rec.Code)
	}
	if msg := decodeError(t, rec.Body.String()); msg != "request timeout" {
		t.Fatalf("error = %q", msg)
	}
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Fatalf("request took %s, timeout was not applied", elapsed)
	}
}

func TestTimeoutWritesResponseWhenHandlerIsSilent(t *testing.T) {
	silent := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		<-r.Context().Done()
	})

	rec := httptest.NewRecorder()
	Timeout(20*time.Millisecond)(silent).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))

	if rec.Code != http.StatusGatewayTimeout {
		t.Fatalf("status = %d, want 504", rec.Code)
	}
}

func TestReadyFailsWhenUpstreamIsDown(t *testing.T) {
	router := NewRouter(NewHandler(&fakeLedger{}, fakeAuth{}, fakeReadiness{err: errors.New("ledger is unavailable")}), fakeVerifier{}, time.Second)

	rec := doRequest(router, http.MethodGet, "/ready", "", nil)
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503", rec.Code)
	}
}

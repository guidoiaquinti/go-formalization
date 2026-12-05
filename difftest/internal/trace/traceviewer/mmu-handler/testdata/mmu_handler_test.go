package traceviewer

import (
	"encoding/json"
	"internal/trace"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestGoLeanMMUHandler(t *testing.T) {
	calls := 0
	compute := func(trace.UtilFlags) ([][]trace.MutatorUtil, error) {
		calls++
		return [][]trace.MutatorUtil{{{Time: 0, Util: 1}, {Time: 100, Util: 1}}}, nil
	}
	handler := MMUHandlerFunc(nil, compute)
	assertRoute := func(handler http.Handler, request *http.Request, route string, wantCalls int) {
		t.Helper()
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, request)
		body := rec.Body.String()
		switch route {
		case "page":
			if rec.Code != http.StatusOK || body != templMMU {
				t.Fatalf("mode %q: expected MMU page, status %d", request.FormValue("mode"), rec.Code)
			}
		case "details":
			if rec.Code != http.StatusBadRequest || !strings.HasPrefix(body, "failed to parse window parameter") {
				t.Fatalf("details: unexpected response %d %q", rec.Code, body)
			}
		case "plot":
			var result struct{ Curve [][]float64 }
			if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &result) != nil || len(result.Curve) != 100 {
				t.Fatalf("plot: unexpected response %d %q", rec.Code, body)
			}
		}
		if calls != wantCalls {
			t.Fatalf("callback called %d times, want %d", calls, wantCalls)
		}
	}
	for _, mode := range []string{"", "Plot", "DETAILS", "plot ", "details,plot", "unknown"} {
		assertRoute(handler, httptest.NewRequest(http.MethodGet, "/?mode="+url.QueryEscape(mode), nil), "page", 0)
	}
	assertRoute(handler, httptest.NewRequest(http.MethodGet, "/?mode=plot&mode=details", nil), "plot", 1)
	assertRoute(handler, httptest.NewRequest(http.MethodGet, "/?mode=details", nil), "details", 1)
	post := httptest.NewRequest(http.MethodPost, "/?mode=plot", strings.NewReader("mode=details"))
	post.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	assertRoute(handler, post, "details", 1)
	assertRoute(MMUHandlerFunc(nil, compute), httptest.NewRequest(http.MethodGet, "/?mode=details", nil), "details", 2)
}

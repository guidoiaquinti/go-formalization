package traceviewer

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestGoLeanTraceHandler(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_TRACE_HANDLER_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	var cases []struct {
		Query, Post, Want string
		Status            int
	}
	if err := json.NewDecoder(file).Decode(&cases); err != nil {
		t.Fatal(err)
	}
	prefix, suffix, ok := strings.Cut(templTrace, "{{PARAMS}}")
	if !ok || strings.Contains(suffix, "{{PARAMS}}") {
		t.Fatal("expected one substitution site in the pinned template")
	}
	handler := TraceHandler()
	for i, tc := range cases {
		req := httptest.NewRequest(http.MethodGet, "/?"+tc.Query, nil)
		if tc.Post != "" {
			req = httptest.NewRequest(http.MethodPost, "/?"+tc.Query, strings.NewReader(tc.Post))
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		}
		want := tc.Want
		if tc.Status == http.StatusOK {
			want = prefix + want + suffix
		}
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != tc.Status || rec.Body.String() != want {
			t.Fatalf("case %d (%q): got status %d, want %d, body match %t", i, tc.Query, rec.Code, tc.Status, rec.Body.String() == want)
		}
	}
}

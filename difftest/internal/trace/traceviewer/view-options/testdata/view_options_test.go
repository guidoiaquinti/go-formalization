package traceviewer

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"runtime"
	"strings"
	"testing"
)

func TestGoLeanViewOptions(t *testing.T) {
	data, err := os.ReadFile(os.Getenv("GOLEAN_TRACEVIEWER_VIEW_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Index, Start, Stop, Location, WantFlags int
		View, Flags, WantRange, WantView        []byte
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	for i, tc := range cases {
		selection := Range{Start: tc.Start, End: tc.Stop}
		view := View{Type: ViewType(tc.View), Ranges: []Range{selection, {Start: tc.Stop, End: tc.Start}}}
		if got := selection.URL(view.Type); got != string(tc.WantRange) {
			t.Fatalf("case %d: Range.URL = %q, want %q", i, got, tc.WantRange)
		}
		var got string
		panicked := func() (value any) {
			defer func() { value = recover() }()
			got = view.URL(tc.Index)
			return nil
		}()
		if tc.Index >= len(view.Ranges) {
			if _, ok := panicked.(runtime.Error); !ok {
				t.Fatalf("case %d: View.URL panic %v", i, panicked)
			}
		} else if panicked != nil || got != string(tc.WantView) {
			t.Fatalf("case %d: View.URL = %q, panic %v, want %q", i, got, panicked, tc.WantView)
		}
		var req *http.Request
		query := url.Values{"flags": {string(tc.Flags), "ignored"}}.Encode()
		switch tc.Location {
		case 0:
			req = httptest.NewRequest("GET", "/mmu?"+query, nil)
		case 1:
			req = httptest.NewRequest("POST", "/mmu?flags=unknown", strings.NewReader(query))
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		case 2:
			req = httptest.NewRequest("GET", "/mmu", nil)
			req.Form = url.Values{"flags": {string(tc.Flags)}}
		}
		if got := requestUtilFlags(req); int(got) != tc.WantFlags {
			t.Fatalf("case %d: flags %q produced %d, want %d", i, tc.Flags, got, tc.WantFlags)
		}
	}
	req := httptest.NewRequest("GET", "/mmu", nil)
	if got := requestUtilFlags(req); got != 0 {
		t.Fatalf("missing flags returned %d", got)
	}
}

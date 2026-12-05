package traceviewer

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

func TestGoLeanStatic(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_TRACEVIEWER_STATIC_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	var cases []struct{ Path, Asset string }
	if err := json.NewDecoder(file).Decode(&cases); err != nil {
		t.Fatal(err)
	}
	handler := StaticHandler()
	assets := map[string]string{
		"trace":      "static/trace_viewer_full.html",
		"components": "static/webcomponents.min.js",
	}
	for _, tc := range cases {
		var want []byte
		status := http.StatusNotFound
		if asset, ok := assets[tc.Asset]; ok {
			want, err = staticContent.ReadFile(asset)
			if err != nil {
				t.Fatal(err)
			}
			status = http.StatusOK
		}
		for _, method := range []string{http.MethodGet, http.MethodHead} {
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequest(method, tc.Path, nil))
			if rec.Code != status {
				t.Fatalf("%s %s: got status %d, want %d", method, tc.Path, rec.Code, status)
			}
			if status == http.StatusOK && method == http.MethodGet && !bytes.Equal(rec.Body.Bytes(), want) {
				t.Fatalf("GET %s: response differs from embedded asset", tc.Path)
			}
			if status == http.StatusOK && method == http.MethodHead && rec.Body.Len() != 0 {
				t.Fatalf("HEAD %s: unexpected response body", tc.Path)
			}
		}
	}
}

package traceviewer

import (
	"bytes"
	"errors"
	"fmt"
	"internal/profile"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

const renderedSVG = "<svg xmlns=\"http://www.w3.org/2000/svg\"/>"

func TestMain(m *testing.M) {
	if len(os.Args) > 1 && os.Args[1] == "tool" {
		if len(os.Args) != 7 || strings.Join(os.Args[1:5], " ") != "tool pprof -svg -output" {
			os.Exit(2)
		}
		data, err := os.ReadFile(os.Args[6])
		if err != nil {
			os.Exit(3)
		}
		if _, err := profile.Parse(bytes.NewReader(data)); err != nil {
			os.Exit(4)
		}
		if os.Getenv("GOLEAN_SVG_RENDER_FAIL") != "" {
			fmt.Fprintln(os.Stderr, "test render failure")
			os.Exit(5)
		}
		if err := os.WriteFile(os.Args[5], []byte(renderedSVG), 0600); err != nil {
			os.Exit(6)
		}
		os.Exit(0)
	}
	os.Exit(m.Run())
}

type failProfileWrite struct {
	*httptest.ResponseRecorder
	failed bool
}

func (w *failProfileWrite) Write(data []byte) (int, error) {
	if !w.failed {
		w.failed = true
		return 0, errors.New("test profile writer")
	}
	return w.ResponseRecorder.Write(data)
}

func TestGoLeanSVGProfile(t *testing.T) {
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	root := os.Getenv("GOLEAN_SVG_TEST_ROOT")
	if root == "" {
		root := t.TempDir()
		if err := os.Mkdir(filepath.Join(root, "bin"), 0700); err != nil {
			t.Fatal(err)
		}
		name := "go"
		if runtime.GOOS == "windows" {
			name += ".exe"
		}
		if err := os.Link(self, filepath.Join(root, "bin", name)); err != nil {
			data, err := os.ReadFile(self)
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(root, "bin", name), data, 0700); err != nil {
				t.Fatal(err)
			}
		}
		cmd := exec.Command(self, "-test.run=^TestGoLeanSVGProfile$")
		cmd.Env = append(os.Environ(), "GOROOT="+root, "GOLEAN_SVG_TEST_ROOT="+root)
		if output, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("profile handler subprocess: %v\n%s", err, output)
		}
		return
	}
	temp := t.TempDir()
	t.Setenv("TMPDIR", temp)
	t.Setenv("TMP", temp)
	t.Setenv("TEMP", temp)
	for _, tc := range []struct {
		name, query, content, message                                     string
		status                                                            int
		pprof, callbackFailure, writerFailure, tempFailure, renderFailure bool
	}{
		{name: "raw", query: "raw=0", content: "application/octet-stream", status: 200, tempFailure: true},
		{name: "raw callback failure", query: "raw=1", status: 500, pprof: true, callbackFailure: true, message: "failed to get records:"},
		{name: "raw write failure", query: "raw=1", status: 500, pprof: true, writerFailure: true, message: "failed to write profile:"},
		{name: "temp failure", status: 500, tempFailure: true, callbackFailure: true, message: "failed to create temp file:"},
		{name: "SVG callback failure", status: 500, callbackFailure: true, message: "failed to generate profile:"},
		{name: "SVG render failure", status: 500, renderFailure: true, message: "failed to execute go tool pprof:"},
		{name: "SVG success", content: "image/svg+xml", status: 200},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("GOLEAN_SVG_RENDER_FAIL", "")
			if tc.renderFailure {
				t.Setenv("GOLEAN_SVG_RENDER_FAIL", "1")
			}
			if tc.tempFailure {
				t.Setenv("TMPDIR", filepath.Join(temp, "missing"))
				t.Setenv("TMP", filepath.Join(temp, "missing"))
				t.Setenv("TEMP", filepath.Join(temp, "missing"))
			}
			req := httptest.NewRequest(http.MethodGet, "/?"+tc.query, nil)
			calls := 0
			handler := SVGProfileHandlerFunc(func(got *http.Request) ([]ProfileRecord, error) {
				if got != req {
					t.Fatal("callback received a different request")
				}
				calls++
				if tc.callbackFailure {
					return nil, errors.New("test records error")
				}
				return []ProfileRecord{{Count: 1, Time: 2}}, nil
			})
			rec := httptest.NewRecorder()
			var writer http.ResponseWriter = rec
			if tc.writerFailure {
				writer = &failProfileWrite{ResponseRecorder: rec}
			}
			handler.ServeHTTP(writer, req)
			wantCalls := 1
			if tc.tempFailure && tc.query == "" {
				wantCalls = 0
			}
			if calls != wantCalls {
				t.Fatalf("callback calls %d, want %d", calls, wantCalls)
			}
			wantType := tc.content
			if tc.status == 500 {
				wantType = "text/plain; charset=utf-8"
			}
			if rec.Code != tc.status || rec.Header().Get("Content-Type") != wantType ||
				(rec.Header().Get("X-Go-Pprof") == "1") != tc.pprof {
				t.Fatalf("unexpected response %d %v %q", rec.Code, rec.Header(), rec.Body.String())
			}
			if tc.status == 500 && !strings.HasPrefix(rec.Body.String(), tc.message) {
				t.Fatalf("unexpected error %q", rec.Body.String())
			}
			if tc.content == "application/octet-stream" {
				parsed, err := profile.Parse(bytes.NewReader(rec.Body.Bytes()))
				if err != nil || len(parsed.Sample) != 1 || parsed.Sample[0].Value[0] != 1 || parsed.Sample[0].Value[1] != 2 {
					t.Fatalf("unexpected raw profile: %v", err)
				}
			}
			if tc.content == "image/svg+xml" && rec.Body.String() != renderedSVG {
				t.Fatalf("unexpected SVG %q", rec.Body.String())
			}
			if entries, err := os.ReadDir(temp); err != nil || len(entries) != 0 {
				t.Fatalf("profile temporary directory after request: %v, %v", entries, err)
			}
		})
	}
}

package traceviewer

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"testing"
)

type failFirstWrite struct {
	*httptest.ResponseRecorder
	failed bool
}

func (w *failFirstWrite) Write(p []byte) (int, error) {
	if !w.failed {
		w.failed = true
		return 0, errors.New("test writer failure")
	}
	return w.ResponseRecorder.Write(p)
}

func TestGoLeanMainHandler(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_MAIN_HANDLER_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	link := regexp.MustCompile(`<li><a href="/trace\?[^"]*">View trace by [^<]*</a></li>`)
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	cases := json.NewDecoder(file)
	if _, err := cases.Token(); err != nil {
		t.Fatal(err)
	}
	for i := 0; cases.More(); i++ {
		var tc struct {
			Views []View
			Want  string
		}
		if err := cases.Decode(&tc); err != nil {
			t.Fatal(err)
		}
		rec := httptest.NewRecorder()
		MainHandler(tc.Views).ServeHTTP(rec, request)
		body := rec.Body.String()
		marker := "whole"
		if strings.Contains(body, "Large traces are split into multiple sections") {
			marker = "split"
		}
		got := strings.Join(append([]string{marker}, link.FindAllString(body, -1)...), "|")
		if rec.Code != http.StatusOK || got != tc.Want {
			t.Fatalf("case %d: got %d %q, want %q", i, rec.Code, got, tc.Want)
		}
	}
	if _, err := cases.Token(); err != nil {
		t.Fatal(err)
	}
	writer := &failFirstWrite{ResponseRecorder: httptest.NewRecorder()}
	MainHandler(nil).ServeHTTP(writer, request)
	if writer.Code != http.StatusInternalServerError || writer.Body.String() != "test writer failure\n" {
		t.Fatalf("initial write failure: got %d %q", writer.Code, writer.Body.String())
	}
}

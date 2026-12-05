package version_test

import (
	"encoding/json"
	"fmt"
	"internal/trace/version"
	"os"
	"strings"
	"testing"
)

func TestGoLeanReadHeader(t *testing.T) {
	data, err := os.ReadFile(os.Getenv("GOLEAN_TRACE_READ_HEADER_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Input   string
		Version version.Version
		Code    int
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	for _, tc := range cases {
		var want string
		switch tc.Code {
		case 1:
			want = "bad file format: not a Go execution trace?"
		case 2:
			want = fmt.Sprintf("unknown or unsupported trace version go 1.%d", tc.Version)
		}
		got, err := version.ReadHeader(strings.NewReader(tc.Input))
		if got != tc.Version || (err != nil) != (tc.Code != 0) || (err != nil && err.Error() != want) {
			t.Fatalf("ReadHeader(%q)=(%d,%v), want (%d,%q)", tc.Input, got, err, tc.Version, want)
		}
	}
}

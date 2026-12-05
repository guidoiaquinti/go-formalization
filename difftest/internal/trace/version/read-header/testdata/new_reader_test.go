package raw

import (
	"bufio"
	"encoding/json"
	"fmt"
	"internal/trace/version"
	"io"
	"os"
	"strings"
	"testing"
)

func TestGoLeanNewReader(t *testing.T) {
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
	for i, tc := range cases {
		stream := bufio.NewReader(strings.NewReader(tc.Input))
		reader, err := NewReader(stream)
		var wantError string
		switch tc.Code {
		case 1:
			wantError = "bad file format: not a Go execution trace?"
		case 2:
			wantError = fmt.Sprintf("unknown or unsupported trace version go 1.%d", tc.Version)
		}
		if tc.Code != 0 {
			if reader != nil || err == nil || err.Error() != wantError {
				t.Fatalf("case %d: NewReader(%q) = %v, %v, want nil and %q", i, tc.Input, reader, err, wantError)
			}
			continue
		}
		if err != nil || reader == nil || reader.r != stream || reader.Version() != tc.Version {
			t.Fatalf("case %d: unexpected reader or error for %q: %+v, %v", i, tc.Input, reader, err)
		}
		specs := tc.Version.Specs()
		if len(reader.specs) != len(specs) ||
			(reader.specs == nil) != (specs == nil) ||
			(len(specs) > 0 && &reader.specs[0] != &specs[0]) {
			t.Fatalf("case %d: version %d did not retain the spec slice", i, tc.Version)
		}
		suffix := tc.Input[strings.IndexByte(tc.Input, 0)+3:]
		remaining, err := io.ReadAll(reader.r)
		if err != nil || string(remaining) != suffix {
			t.Fatalf("case %d: remaining bytes = %q, %v, want %q", i, remaining, err, suffix)
		}
	}
}

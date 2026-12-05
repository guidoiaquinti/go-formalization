package raw

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"testing"
)

type nextLineFailure struct{ err error }

func (r nextLineFailure) Read([]byte) (int, error) {
	return 0, r.err
}

func TestGoLeanNextLine(t *testing.T) {
	data, err := os.ReadFile(os.Getenv("GOLEAN_TRACE_NEXT_LINE_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Input, Want []byte
		Failed      bool
		Remaining   int
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	sentinel := errors.New("scanner read failed")
	for i, tc := range cases {
		var source io.Reader = bytes.NewReader(tc.Input)
		if tc.Failed {
			source = io.MultiReader(source, nextLineFailure{sentinel})
		}
		reader := TextReader{s: bufio.NewScanner(source)}
		var wantErr error
		if tc.Want == nil {
			wantErr = io.EOF
			if tc.Failed {
				wantErr = sentinel
			}
		}
		got, err := reader.nextLine()
		if got != string(tc.Want) || err != wantErr {
			t.Fatalf("case %d input %q: nextLine() = (%q, %v), want (%q, %v)", i, tc.Input, got, err, tc.Want, wantErr)
		}
		remaining := 0
		for reader.s.Scan() {
			remaining++
		}
		if remaining != tc.Remaining {
			t.Fatalf("case %d: %d scanner lines remain, want %d", i, remaining, tc.Remaining)
		}
	}
}

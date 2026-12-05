package raw

import (
	"encoding/json"
	"errors"
	"internal/trace/tracev2"
	"internal/trace/version"
	"io"
	"maps"
	"os"
	"slices"
	"strings"
	"testing"
)

type textConstructorFailure struct{ err error }

func (r textConstructorFailure) Read([]byte) (int, error) {
	return 0, r.err
}

func TestGoLeanNewTextReader(t *testing.T) {
	data, err := os.ReadFile(os.Getenv("GOLEAN_TRACE_NEW_TEXT_READER_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Input, Error string
		Failed       bool
		Code         int
		Version      version.Version
		Rest         []string
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	sentinel := errors.New("injected text read error")
	for i, tc := range cases {
		var source io.Reader = strings.NewReader(tc.Input)
		if tc.Failed {
			source = io.MultiReader(source, textConstructorFailure{sentinel})
		}
		reader, err := NewTextReader(source)
		if tc.Code != 0 {
			matched := err != nil && err.Error() == tc.Error
			switch tc.Code {
			case 1:
				matched = err == io.EOF
			case 2:
				matched = err == sentinel
			}
			if reader != nil || !matched {
				t.Fatalf("case %d input %q: got reader %v and error %v, want code %d and %q", i, tc.Input, reader, err, tc.Code, tc.Error)
			}
			continue
		}
		if err != nil || reader == nil || reader.Version() != tc.Version {
			t.Fatalf("case %d input %q: unexpected reader %v or error %v", i, tc.Input, reader, err)
		}
		specs := tc.Version.Specs()
		if len(reader.specs) != len(specs) ||
			(reader.specs == nil) != (specs == nil) ||
			(len(specs) > 0 && &reader.specs[0] != &specs[0]) ||
			!maps.Equal(reader.names, tracev2.EventNames(specs)) {
			t.Fatalf("case %d: unexpected spec slice or name table", i)
		}
		var rest []string
		for reader.s.Scan() {
			rest = append(rest, reader.s.Text())
		}
		if !slices.Equal(rest, tc.Rest) {
			t.Fatalf("case %d: remaining lines %q, want %q", i, rest, tc.Rest)
		}
	}
}

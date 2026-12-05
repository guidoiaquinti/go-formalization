package raw

import (
	"bytes"
	"encoding/json"
	"errors"
	"internal/trace/tracev2"
	"internal/trace/version"
	"io"
	"os"
	"slices"
	"strings"
	"testing"
)

type textEventReadFailure struct{ err error }

func (r textEventReadFailure) Read([]byte) (int, error) {
	return 0, r.err
}

func TestGoLeanTextReaderReadEvent(t *testing.T) {
	data, err := os.ReadFile(os.Getenv("GOLEAN_TRACE_TEXT_EVENT_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Input           string
		Failed          bool
		Code, Remaining int
		Kind            tracev2.EventType
		Args            []uint64
		Data            []byte
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	sentinel := errors.New("injected text event read error")
	prefixes := [...]string{
		3: "unidentified event: ",
		4: "reading args for Frequency: ",
		5: "unexpected EOF while reading stack: ",
		6: "expected argument \"file\", but got \"wrong\"",
		7: "unexpected EOF while reading data for String: ",
		8: "failed to parse data: ",
	}
	for i, tc := range cases {
		var source io.Reader = strings.NewReader("Trace Go1.26\n" + tc.Input)
		if tc.Failed {
			source = io.MultiReader(source, textEventReadFailure{sentinel})
		}
		reader, err := NewTextReader(source)
		if err != nil {
			t.Fatalf("case %d: constructing reader: %v", i, err)
		}
		got, err := reader.ReadEvent()
		var validError bool
		var ver version.Version
		switch tc.Code {
		case 0:
			validError, ver = err == nil, version.Go126
		case 1:
			validError = err == io.EOF
		case 2:
			validError = err == sentinel
		default:
			validError = err != nil && strings.HasPrefix(err.Error(), prefixes[tc.Code])
		}
		if !validError || got.Version != ver || got.Ev != tc.Kind ||
			!slices.Equal(got.Args, tc.Args) || (got.Args == nil) != (tc.Args == nil) ||
			!bytes.Equal(got.Data, tc.Data) || (got.Data == nil) != (tc.Data == nil) {
			t.Fatalf("case %d input %q: ReadEvent() = %+v, %v; want %+v", i, tc.Input, got, err, tc)
		}
		remaining := 0
		for reader.s.Scan() {
			remaining++
		}
		if remaining != tc.Remaining {
			t.Fatalf("case %d: %d remaining lines, want %d", i, remaining, tc.Remaining)
		}
	}
}

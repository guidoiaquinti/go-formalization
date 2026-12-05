package raw

import (
	"encoding/json"
	"errors"
	"internal/trace/tracev2"
	"internal/trace/version"
	"os"
	"testing"
)

type textEventProbe struct {
	calls int
	text  string
	err   error
}

func (p *textEventProbe) Write(data []byte) (int, error) {
	p.calls++
	p.text += string(data)
	return len(data), p.err
}

func TestGoLeanEventStringAndTextWriter(t *testing.T) {
	data, err := os.ReadFile(os.Getenv("GOLEAN_TRACE_EVENT_STRING_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Kind          int
		Match, Failed bool
		Args          []uint64
		Data          []byte
		Text          string
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	sentinel := errors.New("injected text write failure")
	kinds := [...]tracev2.EventType{tracev2.EvStack, tracev2.EvString, tracev2.EvFrequency}
	for i, tc := range cases {
		event := Event{Version: version.Go126, Ev: kinds[tc.Kind], Args: tc.Args, Data: tc.Data}
		if got := event.String(); got != tc.Text {
			t.Fatalf("case %d: Event.String() = %q, want %q", i, got, tc.Text)
		}
		probe := textEventProbe{}
		if tc.Failed {
			probe.err = sentinel
		}
		writer := TextWriter{v: version.Go126, w: &probe}
		if !tc.Match {
			writer.v = version.Go125
		}
		err := writer.WriteEvent(event)
		if !tc.Match {
			if probe.calls != 0 || err == nil || err.Error() != "mismatched version between writer (go 1.25) and event (go 1.26)" {
				t.Fatalf("case %d: version mismatch made %d writes and returned %v", i, probe.calls, err)
			}
		} else if probe.calls != 1 || probe.text != tc.Text+"\n" || err != probe.err {
			t.Fatalf("case %d: %d writes of %q, err=%v, want one write of %q and err=%v", i, probe.calls, probe.text, err, tc.Text+"\n", probe.err)
		}
	}
}

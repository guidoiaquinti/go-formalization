package raw

import (
	"bytes"
	"encoding/json"
	"errors"
	"internal/trace/tracev2"
	"internal/trace/version"
	"os"
	"slices"
	"testing"
)

type eventWriteProbe struct {
	writes  [][]byte
	failure int
	err     error
}

func (p *eventWriteProbe) Write(data []byte) (int, error) {
	p.writes = append(p.writes, bytes.Clone(data))
	if len(p.writes) == p.failure {
		return 0, p.err
	}
	return len(data), nil
}

func TestGoLeanWriterWriteEvent(t *testing.T) {
	data, err := os.ReadFile(os.Getenv("GOLEAN_TRACE_WRITE_EVENT_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Event                  tracev2.EventType
		Args                   []uint64
		Data, Buffer           []byte
		Matches, Failure, Code int
		Writes                 [][]byte
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	sentinel := errors.New("write failed")
	for i, tc := range cases {
		probe := eventWriteProbe{failure: tc.Failure, err: sentinel}
		v := version.Current
		writer := Writer{w: &probe, v: v, specs: v.Specs(), buf: []byte{254}}
		event := Event{Version: v, Ev: tc.Event, Args: tc.Args, Data: tc.Data}
		if tc.Matches == 0 {
			event.Version = version.Go125
		}
		err := writer.WriteEvent(event)
		validError := err == nil
		if tc.Code == 3 {
			validError = err != nil && err.Error() == "mismatched version between writer (go 1.26) and event (go 1.25)"
		} else if tc.Code != 0 {
			validError = err == sentinel
		}
		if !validError || !slices.EqualFunc(probe.writes, tc.Writes, bytes.Equal) || !bytes.Equal(writer.buf, tc.Buffer) {
			t.Fatalf("case %d: error %v, writes %x, buffer %x; want code %d, writes %x, buffer %x", i, err, probe.writes, writer.buf, tc.Code, tc.Writes, tc.Buffer)
		}
	}
}

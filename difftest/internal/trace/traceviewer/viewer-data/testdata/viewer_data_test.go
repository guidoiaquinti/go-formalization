package traceviewer

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"internal/trace/traceviewer/format"
	"os"
	"testing"
)

func TestGoLeanViewerData(t *testing.T) {
	t.Run("empty-selection-json", replayEmptyViewerSelection)
	data, err := os.ReadFile(os.Getenv("GOLEAN_TRACEVIEWER_DATA_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Start, Stop int64
		Unit        *string
		Events      []struct {
			Event    format.Event
			Required bool
		}
		Digest [32]byte
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	for i, tc := range cases {
		var output bytes.Buffer
		c := ViewerDataTraceConsumer(&output, tc.Start, tc.Stop)
		if tc.Unit != nil {
			c.ConsumeTimeUnit(*tc.Unit)
		}
		c.ConsumeViewerFrame("1", format.Frame{Name: "root"})
		c.ConsumeViewerFrame("2", format.Frame{Name: "leaf", Parent: 1})
		c.ConsumeViewerFrame("3", format.Frame{Name: "unused"})
		for _, entry := range tc.Events {
			c.ConsumeViewerEvent(&entry.Event, entry.Required)
		}
		c.Flush()
		if got := sha256.Sum256(output.Bytes()); got != tc.Digest {
			t.Fatalf("case %d: trace viewer output %q, want digest %x", i, output.Bytes(), tc.Digest)
		}
	}
}

// A consumer asked to serialize a trace with no selected events should
// emit a JSON document with an empty traceEvents array.
func replayEmptyViewerSelection(t *testing.T) {
	var output bytes.Buffer
	c := ViewerDataTraceConsumer(&output, 1, 1)
	c.ConsumeTimeUnit("ns")
	c.ConsumeViewerEvent(&format.Event{Name: "excluded", Phase: "I"}, false)
	c.Flush()
	const pinned = "{\"displayTimeUnit\":\"ns\"\n,], \"stackFrames\":{}\n}"
	if json.Valid(output.Bytes()) || output.String() != pinned {
		t.Fatalf("empty-selection witness changed: %q, pinned %q", output.String(), pinned)
	}
	t.Logf("empty selection produces invalid JSON: %q", output.String())
}

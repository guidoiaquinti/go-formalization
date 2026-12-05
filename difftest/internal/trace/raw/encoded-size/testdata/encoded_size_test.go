package raw

import (
	"encoding/json"
	"internal/trace/tracev2"
	"internal/trace/version"
	"os"
	"testing"
)

func TestGoLeanEncodedSize(t *testing.T) {
	data, err := os.ReadFile(os.Getenv("GOLEAN_TRACE_ENCODED_SIZE_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		HasData bool
		Length  int
		Args    []uint64
		Want    int
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	var payload [16385]byte
	for i, tc := range cases {
		event := Event{Version: version.Current, Ev: tracev2.EvStack, Args: tc.Args, Data: payload[:tc.Length]}
		if tc.HasData {
			event.Ev = tracev2.EvString
		}
		if got := event.EncodedSize(); got != tc.Want {
			t.Fatalf("case %d %+v: Go returned %d", i, tc, got)
		}
	}
}

package raw

import (
	"bytes"
	"encoding/json"
	"os"
	"testing"
)

func TestGoLeanReadData(t *testing.T) {
	data, err := os.ReadFile(os.Getenv("GOLEAN_TRACE_READ_DATA_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Input, Payload []byte
		Error          string
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	for i, tc := range cases {
		payload, err := readData(string(tc.Input))
		if !bytes.Equal(payload, tc.Payload) || (payload == nil) != (tc.Payload == nil) ||
			(err == nil) != (tc.Error == "") || (err != nil && err.Error() != tc.Error) {
			t.Fatalf("case %d readData(%q) = (%#v, %v), want (%#v, %q)", i, tc.Input, payload, err, tc.Payload, tc.Error)
		}
	}
}

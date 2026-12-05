package raw

import (
	"encoding/json"
	"os"
	"testing"
)

func TestGoLeanReadArg(t *testing.T) {
	data, err := os.ReadFile(os.Getenv("GOLEAN_TRACE_READ_ARG_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Input, Name, Rest []byte
		Value             uint64
		Error             string
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	for i, tc := range cases {
		name, value, rest, err := readArg(string(tc.Input))
		if name != string(tc.Name) || value != tc.Value || rest != string(tc.Rest) ||
			(err == nil) != (tc.Error == "") || (err != nil && err.Error() != tc.Error) {
			t.Fatalf("case %d input %q: got (%q, %d, %q, %v), want (%q, %d, %q, %q)",
				i, tc.Input, name, value, rest, err, tc.Name, tc.Value, tc.Rest, tc.Error)
		}
	}
}

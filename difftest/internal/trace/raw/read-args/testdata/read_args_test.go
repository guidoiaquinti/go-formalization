package raw

import (
	"encoding/json"
	"os"
	"slices"
	"testing"
)

func TestGoLeanReadArgs(t *testing.T) {
	data, err := os.ReadFile(os.Getenv("GOLEAN_TRACE_READ_ARGS_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Input  string
		Names  []string
		Values []uint64
		Error  string
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	for i, tc := range cases {
		values, err := readArgs(tc.Input, tc.Names)
		if !slices.Equal(values, tc.Values) || (values == nil) != (tc.Values == nil) ||
			(err == nil) != (tc.Error == "") || (err != nil && err.Error() != tc.Error) {
			t.Fatalf("case %d readArgs(%q, %q) = (%#v, %v), want (%#v, %q)", i, tc.Input, tc.Names, values, err, tc.Values, tc.Error)
		}
	}
}

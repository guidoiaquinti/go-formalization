package raw

import (
	"encoding/json"
	"os"
	"testing"
)

func TestGoLeanReadToken(t *testing.T) {
	data, err := os.ReadFile(os.Getenv("GOLEAN_TRACE_READ_TOKEN_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct{ Input, Token, Rest []byte }
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	for i, tc := range cases {
		token, rest := readToken(string(tc.Input))
		if token != string(tc.Token) || rest != string(tc.Rest) {
			t.Fatalf("case %d input %q: got (%q, %q), want (%q, %q)", i, tc.Input, token, rest, tc.Token, tc.Rest)
		}
	}
}

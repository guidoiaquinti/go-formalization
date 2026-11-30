package json

import (
	"encoding/gob"
	"errors"
	"os"
	"testing"
)

func TestGoLeanAppendIndent(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_APPEND_INDENT"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	var fixtures []struct {
		Source, Prefix, Indent, Want string
		Valid                        bool
	}
	if err := gob.NewDecoder(file).Decode(&fixtures); err != nil {
		t.Fatal(err)
	}
	for i, tc := range fixtures {
		dst := append(make([]byte, 0, 32+i%64), "P\n "...)
		got, err := appendIndent(dst, []byte(tc.Source), tc.Prefix, tc.Indent)
		var syntax *SyntaxError
		if (err == nil) != tc.Valid || !tc.Valid && !errors.As(err, &syntax) || string(got) != tc.Want {
			t.Fatalf("case %d (%+v): bytes %q, error %v", i, tc, got, err)
		}
	}
}

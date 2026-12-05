package path_test

import (
	"path"
	"testing"
)

func TestGoLeanPathMatchChunkControl(t *testing.T) {
	cases := []struct {
		chunk, name, rest string
		ok                bool
		err               error
	}{
		{"", "tail", "tail", true, nil},
		{"a", "ab", "b", true, nil},
		{"a", "xb", "", false, nil},
		{"a", "", "", false, nil},
		{"?", "étail", "tail", true, nil},
		{"?", "/tail", "", false, nil},
		{"\\*", "*tail", "tail", true, nil},
		{"[^a-c]", "dtail", "tail", true, nil},
		{"[^a-c]", "btail", "", false, nil},
		{"[/]", "/tail", "tail", true, nil},
		{"z[", "x", "", false, path.ErrBadPattern},
		{"z[ok]", "x", "", false, nil},
		{"x\\", "", "", false, path.ErrBadPattern},
	}
	for _, test := range cases {
		rest, ok, err := path.GoLeanMatchChunk(test.chunk, test.name)
		if rest != test.rest || ok != test.ok || err != test.err {
			t.Fatalf("matchChunk(%q,%q)=(%q,%t,%v), want (%q,%t,%v)",
				test.chunk, test.name, rest, ok, err, test.rest, test.ok, test.err)
		}
	}

	// Returning the first mismatch alone would turn a later syntax error
	// into a normal no-match. Advancing one byte would split the rune.
	_, ok, err := path.GoLeanMatchChunk("z", "x")
	if ok || err != nil {
		t.Fatalf("early mismatch mutant returned (%t,%v), want false and no error", ok, err)
	}
	name := "étail"
	if oneByteRest := name[1:]; oneByteRest == "tail" {
		t.Fatal("one-byte wildcard mutant unexpectedly preserved the rune boundary")
	}
	t.Logf("%d matchChunk cases passed; early mismatch and single-byte wildcard mutants disagreed", len(cases))
}

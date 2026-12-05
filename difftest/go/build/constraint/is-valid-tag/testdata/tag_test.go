package constraint

import (
	"encoding/gob"
	"os"
	"testing"
)

func TestGoLeanIsValidTag(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_VALID_TAG_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	var cases []struct {
		Tag  string
		Want bool
	}
	if err := gob.NewDecoder(file).Decode(&cases); err != nil {
		t.Fatal(err)
	}
	for _, c := range cases {
		if got := isValidTag(c.Tag); got != c.Want {
			t.Fatalf("isValidTag(%q) = %t, want %t", c.Tag, got, c.Want)
		}
	}
}

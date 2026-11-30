package strconv_test

import (
	"encoding/gob"
	"fmt"
	"internal/strconv"
	"io"
	"os"
	"testing"
)

type floatPrefixFixture struct {
	Input, Prefix string
	Want          string
}

func TestGoLeanFloatPrefix(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_STRCONV_FLOAT_PREFIX"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	decoder := gob.NewDecoder(file)
	for {
		var c floatPrefixFixture
		if err := decoder.Decode(&c); err != nil {
			if err == io.EOF {
				return
			}
			t.Fatal(err)
		}
		common, word, consumed, ok := strconv.GoLeanFloatPrefix(c.Input, c.Prefix)
		if got := fmt.Sprintf("%d %d %d %t", common, word, consumed, ok); got != c.Want {
			t.Fatalf("input %q, prefix %q: Go got %q, want %q", c.Input, c.Prefix, got, c.Want)
		}
	}
}

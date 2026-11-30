package syntax

import (
	"bufio"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"testing"
)

func TestGoLeanCanonicalName(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_CANONICAL_NAME_ROWS"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	rows := bufio.NewReader(file)
	for {
		var input, want string
		n, err := fmt.Fscan(rows, &input, &want)
		if n == 0 && err == io.EOF {
			return
		}
		if err != nil {
			t.Fatal(err)
		}
		raw, err := hex.DecodeString(input[1:])
		if err != nil {
			t.Fatal(err)
		}
		if observed := fmt.Sprintf("x%x", canonicalName(string(raw))); observed != want {
			t.Fatalf("input %q: got %s, want %s", raw, observed, want)
		}
	}
}

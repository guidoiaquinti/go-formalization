package json

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"testing"
)

func TestGoLeanDurationNumeric(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_DURATION_NUMERIC"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	reader := bufio.NewReader(f)
	count := 0
	for {
		var base uint64
		var want bool
		n, err := fmt.Fscan(reader, &base, &want)
		if n == 0 && err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		receiver := durationArshaler{base: base}
		if got := receiver.isNumeric(); got != want {
			t.Fatalf("base %d: Go %t, expected %t", base, got, want)
		}
		count++
	}
	if count != 60010 {
		t.Fatalf("got %d cases, expected 60010", count)
	}
	t.Logf("all %d cases passed", count)
}

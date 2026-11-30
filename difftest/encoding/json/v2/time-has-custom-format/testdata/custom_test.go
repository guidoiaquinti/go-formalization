package json

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"testing"
)

func TestGoLeanTimeCustomFormat(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_TIME_CUSTOM_FORMAT"))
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
		receiver := timeArshaler{base: base}
		if got := receiver.hasCustomFormat(); got != want {
			t.Fatalf("base %d: Go %t, expected %t", base, got, want)
		}
		count++
	}
	if count != 60009 {
		t.Fatalf("got %d cases, expected 60009", count)
	}
	t.Logf("all %d cases passed", count)
}

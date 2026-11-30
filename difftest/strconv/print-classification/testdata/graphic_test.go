package strconv_test

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strconv"
	"testing"
)

func TestGoLeanGraphicList(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_STRCONV_GRAPHIC_ROWS"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	rows := bufio.NewReader(file)
	for {
		var r rune
		var want bool
		n, err := fmt.Fscan(rows, &r, &want)
		if n == 0 && err == io.EOF {
			return
		}
		if err != nil {
			t.Fatal(err)
		}
		if got := strconv.GoLeanIsInGraphicList(r); got != want {
			t.Fatalf("rune %d: got %t, want %t", r, got, want)
		}
	}
}

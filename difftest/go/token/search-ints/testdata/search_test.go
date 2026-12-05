package token

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"testing"
)

func TestGoLeanSearchInts(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_SEARCH_INT_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	input := bufio.NewReader(file)
	for row := 0; ; row++ {
		var n, target, want int
		count, err := fmt.Fscan(input, &n, &target, &want)
		if count == 0 && err == io.EOF && row > 0 {
			return
		}
		if err != nil {
			t.Fatalf("row %d: %v", row, err)
		}
		values := make([]int, n)
		for i := range values {
			if _, err := fmt.Fscan(input, &values[i]); err != nil {
				t.Fatalf("row %d element %d: %v", row, i, err)
			}
		}
		if got := searchInts(values, target); got != want {
			t.Fatalf("searchInts(%v, %d) = %d, want %d", values, target, got, want)
		}
	}
}

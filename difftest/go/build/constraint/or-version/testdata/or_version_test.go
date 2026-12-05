package constraint

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"testing"
)

func TestGoLeanVersionBounds(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_OR_VERSION_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	input := bufio.NewReader(file)
	for {
		var x, y int
		count, err := fmt.Fscan(input, &x, &y)
		if count == 0 && err == io.EOF {
			return
		}
		if err != nil {
			t.Fatal(err)
		}
		if got, want := orVersion(x, y), min(x, y); got != want {
			t.Fatalf("orVersion(%d, %d) = %d, want %d", x, y, got, want)
		}
		if got, want := andVersion(x, y), max(x, y); got != want {
			t.Fatalf("andVersion(%d, %d) = %d, want %d", x, y, got, want)
		}
	}
}

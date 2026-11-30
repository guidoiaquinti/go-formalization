package crypto

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"testing"
)

func TestGoLeanHashUnavailableError(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_HASH_UNAVAILABLE_IDS"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := bufio.NewReader(file)
	for {
		var id Hash
		n, err := fmt.Fscan(reader, &id)
		if n == 0 && err == io.EOF {
			return
		}
		if err != nil {
			t.Fatal(err)
		}
		want := "crypto: requested hash function unavailable: " + id.String()
		if got := hashUnavailableError(id).Error(); got != want {
			t.Fatalf("ID %d: got %q, want %q", uint(id), got, want)
		}
	}
}

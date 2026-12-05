package rand_test

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"testing"
)

func TestGoLeanGlobalUint32(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_RAND_GLOBAL_UINT32_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	for n := 0; scanner.Scan(); n++ {
		var mode int
		var word int64
		var want string
		if _, err := fmt.Fscan(strings.NewReader(scanner.Text()), &mode, &word, &want); err != nil {
			t.Fatalf("case %d: %v", n, err)
		}
		if got := observeGlobalUint32(t, mode, word); got != want {
			t.Fatalf("case %d, mode=%d, word=%#x: Uint32 observation = %s, want %s", n, mode, word, got, want)
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
}

package aes

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanAESKeySizeError(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_AES_KEY_SIZE_ERROR"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	scanner := bufio.NewScanner(f)
	rows := 0
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) != 2 || fields[0] != strconv.Itoa(strconv.IntSize) {
			t.Fatalf("row %d: unexpected fixture", rows)
		}
		size, err := strconv.Atoi(fields[1])
		if err != nil {
			t.Fatal(err)
		}
		if got, want := KeySizeError(size).Error(), fmt.Sprintf("crypto/aes: invalid key size %d", size); got != want {
			t.Fatalf("KeySizeError(%d): got %q, want %q", size, got, want)
		}
		rows++
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
	if rows != 51026 {
		t.Fatalf("got %d profiles, want 51026", rows)
	}
}

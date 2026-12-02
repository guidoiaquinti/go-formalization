package gcm

import (
	"bufio"
	"os"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

func checkNilMetadata(t *testing.T, name string, blockSize func() int) {
	t.Helper()
	defer func() {
		if _, ok := recover().(runtime.Error); !ok {
			t.Errorf("%s: expected a runtime panic for nil receiver", name)
		}
	}()
	blockSize()
}

func TestGoLeanGCMNonceSize(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_GCM_FALLBACK_NONCE_SIZE"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := 0
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if rows == 0 {
			if len(fields) != 1 || fields[0] != "0" {
				t.Fatal("expected nil receiver fixture")
			}
			var receiver *GCM
			checkNilMetadata(t, "NonceSize", receiver.NonceSize)
			checkNilMetadata(t, "Overhead", receiver.Overhead)
		} else {
			if len(fields) != 3 || fields[0] != "1" {
				t.Fatalf("row %d: expected cached size fixture", rows)
			}
			size, err := strconv.Atoi(fields[1])
			if err != nil {
				t.Fatal(err)
			}
			tag, err := strconv.Atoi(fields[2])
			if err != nil {
				t.Fatal(err)
			}
			receiver := GCM{nonceSize: size, tagSize: tag}
			if got := receiver.NonceSize(); got != size {
				t.Fatalf("row %d: NonceSize got %d, want %d", rows, got, size)
			}
			if got := receiver.Overhead(); got != tag {
				t.Fatalf("row %d: Overhead got %d, want %d", rows, got, tag)
			}
		}
		rows++
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
	if rows != 51008 {
		t.Fatalf("got %d rows, want 51008", rows)
	}
}

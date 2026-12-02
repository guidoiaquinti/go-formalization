package cipher

import (
	"bufio"
	"os"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

func checkNilBlockSize(t *testing.T, name string, blockSize func() int) {
	t.Helper()
	defer func() {
		if _, ok := recover().(runtime.Error); !ok {
			t.Errorf("%s: expected a runtime panic for nil receiver", name)
		}
	}()
	blockSize()
}

func TestGoLeanCBCEncrypterBlockSize(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_CBC_ENCRYPTER_SIZE"))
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
			var encrypter *cbcEncrypter
			var decrypter *cbcDecrypter
			checkNilBlockSize(t, "encrypter", encrypter.BlockSize)
			checkNilBlockSize(t, "decrypter", decrypter.BlockSize)
		} else {
			if len(fields) != 2 || fields[0] != "1" {
				t.Fatalf("row %d: expected cached size fixture", rows)
			}
			size, err := strconv.Atoi(fields[1])
			if err != nil {
				t.Fatal(err)
			}
			encrypter := cbcEncrypter{blockSize: size}
			decrypter := cbcDecrypter{blockSize: size}
			if got := encrypter.BlockSize(); got != size {
				t.Fatalf("row %d: encrypter got %d, want %d", rows, got, size)
			}
			if got := decrypter.BlockSize(); got != size {
				t.Fatalf("row %d: decrypter got %d, want %d", rows, got, size)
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

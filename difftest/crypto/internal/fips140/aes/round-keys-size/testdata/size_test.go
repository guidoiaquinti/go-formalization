package aes

import (
	"bufio"
	"os"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanRoundKeysSize(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_AES_ROUND_KEYS_SIZE"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	scanner := bufio.NewScanner(f)
	if !scanner.Scan() || scanner.Text() != "0" {
		t.Fatal("expected nil receiver fixture")
	}
	func() {
		defer func() {
			if _, ok := recover().(runtime.Error); !ok {
				t.Error("nil receiver did not panic")
			}
		}()
		var block *blockExpanded
		block.roundKeysSize()
	}()
	rows := 1
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) != 3 || fields[0] != "1" || fields[2] != strconv.Itoa(strconv.IntSize) {
			t.Fatalf("row %d: unexpected fixture", rows)
		}
		rounds, err := strconv.Atoi(fields[1])
		if err != nil {
			t.Fatal(err)
		}
		block := blockExpanded{rounds: rounds}
		want := int(uint(rounds)*4 + 4)
		if got := block.roundKeysSize(); got != want {
			t.Fatalf("rounds %d: got %d, want %d", rounds, got, want)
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

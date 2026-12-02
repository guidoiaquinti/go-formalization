package aes

import (
	"bufio"
	"os"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

func invokeSchedule(block *Block) (view []uint32, raised any) {
	defer func() { raised = recover() }()
	return EncryptionKeySchedule(block), nil
}

func TestGoLeanEncryptionKeySchedule(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_AES_ENCRYPTION_KEY_SCHEDULE"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	scanner := bufio.NewScanner(f)
	if !scanner.Scan() || scanner.Text() != "0" {
		t.Fatal("expected nil receiver fixture")
	}
	if _, raised := invokeSchedule(nil); raised == nil {
		t.Fatal("nil block did not panic")
	}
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
		var block Block
		block.rounds = rounds
		for i := range block.enc {
			block.enc[i] = uint32(i + 1)
			block.dec[i] = ^uint32(i)
		}
		view, raised := invokeSchedule(&block)
		length := int(uint(rounds)*4 + 4)
		if length < 0 || length > len(block.enc) {
			if _, ok := raised.(runtime.Error); !ok {
				t.Fatalf("rounds %d: expected bounds panic, got %v", rounds, raised)
			}
		} else {
			if raised != nil || len(view) != length || cap(view) != len(block.enc) {
				t.Fatalf("rounds %d: wrong view length %d capacity %d or panic %v", rounds, len(view), cap(view), raised)
			}
			for i, word := range view {
				if word != uint32(i+1) {
					t.Fatalf("rounds %d: word %d got %d", rounds, i, word)
				}
			}
			view[:cap(view)][0] = 0xff
			if block.enc[0] != 0xff || block.dec[0] != ^uint32(0) {
				t.Fatal("view does not alias encryption storage")
			}
		}
		rows++
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
	if rows != 51021 {
		t.Fatalf("got %d rows, want 51021", rows)
	}
}

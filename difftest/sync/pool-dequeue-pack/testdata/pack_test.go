package sync_test

import (
	"bufio"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"sync"
	"testing"
)

func TestGoLeanPoolDequeuePack(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_POOL_DEQUEUE_PACK_INPUT"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	input := bufio.NewReader(file)
	for row := 0; ; row++ {
		var head, tail uint32
		var word uint64
		if n, err := fmt.Fscan(input, &head, &tail, &word); err != nil {
			if n == 0 && err == io.EOF && row > 0 {
				break
			}
			t.Fatalf("row %d: %v", row, err)
		}
		var halves [8]byte
		binary.BigEndian.PutUint32(halves[:4], head)
		binary.BigEndian.PutUint32(halves[4:], tail)
		want := binary.BigEndian.Uint64(halves[:])
		if zero, nilReceiver := sync.GoLeanPoolDequeuePack(head, tail); zero != want || nilReceiver != want {
			t.Fatalf("pack(%#x, %#x): zero receiver %#x, nil receiver %#x, want %#x", head, tail, zero, nilReceiver, want)
		}
		binary.BigEndian.PutUint64(halves[:], word)
		wantHalves := [2]uint32{binary.BigEndian.Uint32(halves[:4]), binary.BigEndian.Uint32(halves[4:])}
		if zero, nilReceiver := sync.GoLeanPoolDequeueUnpack(word); zero != wantHalves || nilReceiver != wantHalves {
			t.Fatalf("unpack(%#x): zero receiver %v, nil receiver %v, want %v", word, zero, nilReceiver, wantHalves)
		}
	}
}

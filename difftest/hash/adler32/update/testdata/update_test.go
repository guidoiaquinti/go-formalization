package adler32

import (
	"bytes"
	"fmt"
	"math/rand/v2"
	"os"
	"strings"
	"testing"
)

func perByteReference(word uint32, data []byte) uint32 {
	low, high := uint64(word&0xffff), uint64(word>>16)
	for _, b := range data {
		low = (low + uint64(b)) % 65521
		high = (high + low) % 65521
	}
	return uint32(high*65536 + low)
}

func captureWrite(target *digest, data []byte) (result string) {
	defer func() {
		if recovered := recover(); recovered != nil {
			result = "panic"
		}
	}()
	n, err := target.Write(data)
	if err != nil {
		return fmt.Sprintf("unexpected error: %v", err)
	}
	return fmt.Sprintf("%d %d nil", *target, n)
}

func TestGoLeanAdler32Update(t *testing.T) {
	var rows strings.Builder
	add := func(present bool, word uint32, data []byte) {
		t.Helper()
		expected := perByteReference(word, data)
		original := bytes.Clone(data)
		if got := update(digest(word), data); uint32(got) != expected {
			t.Fatalf("update(word=%08x, data=%x) = %08x, want %08x", word, data, got, expected)
		}
		var state *digest
		expectedWrite := "panic"
		if present {
			initial := digest(word)
			state = &initial
			expectedWrite = fmt.Sprintf("%d %d nil", expected, len(data))
		}
		if result := captureWrite(state, data); result != expectedWrite {
			t.Fatalf("Write(present=%t, word=%08x, data=%x) = %q, want %q", present, word, data, result, expectedWrite)
		}
		expectedChecksum := perByteReference(1, data)
		if got := Checksum(data); got != expectedChecksum {
			t.Fatalf("Checksum(data=%x) = %08x, want %08x", data, got, expectedChecksum)
		}
		if !bytes.Equal(data, original) {
			t.Fatalf("digest operations modified input: got %x, want %x", data, original)
		}
		flag := 0
		if present {
			flag = 1
		}
		fmt.Fprintf(&rows, "%d %d", flag, word)
		for _, octet := range data {
			fmt.Fprintf(&rows, " %d", octet)
		}
		fmt.Fprintf(&rows, "|%d|%s|%d\n", expected, expectedWrite, expectedChecksum)
	}

	add(true, 0xffffffff, nil)
	add(true, 0xaaaaffff, []byte{})
	add(false, 0, nil)
	add(false, 1, []byte{255})
	add(true, 1, []byte("Wikipedia"))
	for b := range 256 {
		add(true, 0xffffffff, []byte{byte(b)})
	}
	for _, size := range []int{2, 3, 4, 5, 5551, 5552, 5553, 11103, 11104, 11105} {
		add(true, 0xffffffff, bytes.Repeat([]byte{255}, size))
		data := make([]byte, size)
		for i := range data {
			data[i] = byte(i*29 + 7)
		}
		add(true, 0x8000ffff, data)
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 17_000 {
			data := make([]byte, random.IntN(81))
			for i := range data {
				data[i] = byte(random.Uint32())
			}
			add(true, random.Uint32(), data)
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_ADLER32_UPDATE_ROWS"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}

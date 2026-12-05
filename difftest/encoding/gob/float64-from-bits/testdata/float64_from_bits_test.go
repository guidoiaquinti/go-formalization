package gob

import (
	"bufio"
	"encoding/binary"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"testing"
)

func TestGoLeanFloat64FromBits(t *testing.T) {
	file, err := os.Create(os.Getenv("GOLEAN_GOB_FLOAT64_FROM_BITS_ROWS"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	rows := bufio.NewWriter(file)
	checkWord := func(word uint64) {
		t.Helper()
		var bytes [8]byte
		binary.BigEndian.PutUint64(bytes[:], word)
		want := binary.LittleEndian.Uint64(bytes[:])
		got := math.Float64bits(float64FromBits(word))
		if got != want {
			t.Fatalf("float64FromBits(%016x) = %016x, want %016x", word, got, want)
		}
		if _, err := fmt.Fprintln(rows, word, got); err != nil {
			t.Fatal(err)
		}
	}
	for _, word := range []uint64{
		0, 0x8000000000000000, 1, 0x8000000000000001,
		0x0010000000000000, 0x8010000000000000,
		0x3ff0000000000000, 0xbff0000000000000,
		0x7fefffffffffffff, 0xffefffffffffffff,
		0x7ff0000000000000, 0xfff0000000000000,
		0x7ff0000000000001, 0xfff8000000000001,
		0x0123456789abcdef, 0xffffffffffffffff,
	} {
		var bytes [8]byte
		binary.LittleEndian.PutUint64(bytes[:], word)
		checkWord(binary.BigEndian.Uint64(bytes[:]))
	}
	for bit := range 64 {
		word := uint64(1) << bit
		checkWord(word)
		checkWord(^word)
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 17000 {
			checkWord(random.Uint64())
		}
	}
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}

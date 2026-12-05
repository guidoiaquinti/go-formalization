package xml

import (
	"bufio"
	"bytes"
	"fmt"
	"math"
	"math/big"
	"math/rand"
	"os"
	"strconv"
	"strings"
	"testing"
)

func positionResult(run func() string) (out string) {
	defer func() {
		if recover() != nil {
			out = "panic"
		}
	}()
	return run()
}

func xmlColumnReference(offset, start int64) int64 {
	column := new(big.Int).Sub(big.NewInt(offset), big.NewInt(start))
	column.Add(column, big.NewInt(1))
	modulus := new(big.Int).Lsh(big.NewInt(1), strconv.IntSize)
	column.Mod(column, modulus)
	if column.Bit(strconv.IntSize-1) != 0 {
		column.Sub(column, modulus)
	}
	return column.Int64()
}

func TestGoLeanDecoderPosition(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_XML_POSITION_ROWS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := bufio.NewWriter(f)
	emit := func(decoder *Decoder, offset, start int64, line, next, length, consumed int, expected string) {
		t.Helper()
		present := 0
		if decoder != nil {
			present = 1
		}
		input := fmt.Sprintf("%d %d %d %d %d %d %d %d", strconv.IntSize, present, offset, start, line, next, length, consumed)
		gotOffset := positionResult(func() string { return fmt.Sprint(decoder.InputOffset()) })
		gotPosition := positionResult(func() string {
			l, c := decoder.InputPos()
			return fmt.Sprintf("%d,%d", l, c)
		})
		gotSaved := positionResult(func() string { return fmt.Sprint(decoder.savedOffset()) })
		got := strings.Join([]string{gotOffset, gotPosition, gotSaved}, " ")
		if got != expected {
			t.Fatalf("position row %s: got %q, want %q", input, got, expected)
		}
		if _, err := fmt.Fprintf(rows, "%s|%s\n", input, expected); err != nil {
			t.Fatal(err)
		}
	}
	synthetic := func(offset, start int64, line, next, length, consumed int) {
		t.Helper()
		decoder := &Decoder{offset: offset, linestart: start, line: line, nextByte: next}
		saved := "panic"
		if length >= 0 {
			decoder.saved = bytes.NewBuffer(make([]byte, length))
			decoder.saved.Next(consumed)
			adjustment := 0
			if next >= 0 {
				adjustment = 1
			}
			saved = strconv.Itoa(length - (consumed + adjustment))
		}
		want := fmt.Sprintf("%d %d,%d %s", offset, line, xmlColumnReference(offset, start), saved)
		emit(decoder, offset, start, line, next, length, consumed, want)
	}

	emit(nil, 0, 0, 0, 0, -1, 0, "panic panic panic")
	synthetic(0, 0, 0, 0, -1, 0)
	synthetic(0, 0, 1, -1, 0, 0)
	synthetic(0, 0, 1, 0, 0, 0)
	synthetic(18, 12, 3, 255, 12, 4)
	synthetic(18, 12, 3, -2, 12, 12)
	synthetic(math.MaxInt64, 0, math.MaxInt, math.MaxInt, 1, 0)
	synthetic(math.MinInt64, 1, math.MinInt, math.MinInt, 1, 0)
	synthetic(math.MaxInt32, -1, -1, -1, 25, 16)
	synthetic(math.MinInt32, 1, -1, 1, 25, 16)

	decoder := NewDecoder(strings.NewReader("<r>\nα\r\n</r>"))
	emit(decoder, 0, 0, 1, -1, -1, 0, "0 1,1 panic")
	for _, step := range []struct {
		offset, start int64
		line          int
		want          string
	}{
		{3, 0, 1, "3 1,4 panic"},
		{8, 8, 3, "8 3,1 panic"},
		{12, 8, 3, "12 3,5 panic"},
	} {
		if _, err := decoder.Token(); err != nil {
			t.Fatal(err)
		}
		emit(decoder, step.offset, step.start, step.line, decoder.nextByte, -1, 0, step.want)
	}

	seeds := []int64{17, 2718, 65537}
	for sample, seed := range seeds {
		rng := rand.New(rand.NewSource(seed))
		for range 50000*(sample+1)/len(seeds) - 50000*sample/len(seeds) {
			offset, start := int64(rng.Uint64()), int64(rng.Uint64())
			line, next := int(rng.Uint64()), int(rng.Uint64())
			length := rng.Intn(130) - 1
			consumed := 0
			if length >= 0 {
				consumed = rng.Intn(length + 1)
			}
			synthetic(offset, start, line, next, length, consumed)
		}
	}
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}

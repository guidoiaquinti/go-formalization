package gob

import (
	"bufio"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"strconv"
	"testing"
)

type leanFloat32Overflow struct{}

func (*leanFloat32Overflow) Error() string { return "distinct typed nil overflow" }

func TestGoLeanFloat32FromBits(t *testing.T) {
	file, err := os.Create(os.Getenv("GOLEAN_GOB_FLOAT32_FROM_BITS_ROWS"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	rows := bufio.NewWriter(file)
	sentinels := []error{errors.New("floating overflow"), nil, (*leanFloat32Overflow)(nil)}
	checkWord := func(word uint64, token int) {
		t.Helper()
		var bytes [8]byte
		binary.LittleEndian.PutUint64(bytes[:], word)
		input := binary.BigEndian.Uint64(bytes[:])
		value := math.Float64frombits(word)
		magnitude := math.Abs(value)
		overflow := !math.IsNaN(value) && !math.IsInf(value, 0) && magnitude > math.MaxFloat32
		sentinel := sentinels[token]
		var panicValue any
		got := func() (bits uint64) {
			defer func() { panicValue = recover() }()
			return math.Float64bits(float32FromBits(input, sentinel))
		}()
		out := strconv.FormatUint(got, 10)
		if overflow {
			wrapped, ok := panicValue.(gobError)
			if !ok || wrapped.err != sentinel {
				t.Fatalf("word %016x token %d gave panic %#v, want matching gobError", word, token, panicValue)
			}
			out = "overflow " + strconv.Itoa(token)
		} else if panicValue != nil || got != word {
			t.Fatalf("word %016x returned %016x and panic %#v", word, got, panicValue)
		}
		if _, err := fmt.Fprintf(rows, "%d %d|%s\n", input, token, out); err != nil {
			t.Fatal(err)
		}
	}
	const limit = 0x47efffffe0000000
	for _, magnitude := range []uint64{
		0, 1, 0x0010000000000000, 0x36a0000000000000, 0x380fffffe0000000,
		0x3810000000000000, 0x3ff0000000000001, limit - 1, limit, limit + 1,
		0x47f0000000000000, 0x7fefffffffffffff, 0x7ff0000000000000,
		0x7ff0000000000001, 0x7ff8000000000017, 0x7fffffffffffffff,
	} {
		for token := range sentinels {
			checkWord(magnitude, token)
			checkWord(magnitude|1<<63, token)
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for i := range 17000 {
			word := random.Uint64()
			if i%2 == 0 {
				word = limit - 1024 + random.Uint64N(2049) | (word & (1 << 63))
			}
			checkWord(word, random.IntN(len(sentinels)))
		}
	}
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}

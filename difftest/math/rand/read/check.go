package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"log"
	"math"
	"math/rand"
	randv2 "math/rand/v2"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type scriptedSource struct {
	words [7]uint64
	calls int
}

func (s *scriptedSource) Seed(int64) { panic("unexpected Seed") }

func (s *scriptedSource) Int63() int64 {
	word := s.words[s.calls]
	s.calls++
	return int64(word)
}

func (s *scriptedSource) Uint64() uint64 { panic("Read must use Int63") }

func render(data []byte, calls int) string {
	var result strings.Builder
	for i, b := range data {
		if i > 0 {
			result.WriteByte(',')
		}
		result.WriteString(strconv.Itoa(int(b)))
	}
	fmt.Fprintf(&result, ":%d", calls)
	return result.String()
}

func main() {
	var input strings.Builder
	var expected []string
	add := func(first, second int, words [7]uint64) {
		source := &scriptedSource{words: words}
		r := rand.New(source)
		var stream []byte
		for _, word := range words {
			var block [8]byte
			binary.LittleEndian.PutUint64(block[:], word)
			stream = append(stream, block[:7]...)
		}

		fmt.Fprintf(&input, "%d %d", first, second)
		for _, word := range words {
			fmt.Fprintf(&input, " %d", word)
		}
		input.WriteByte('\n')
		var offset int
		observations := make([]string, 0, 3)
		for _, size := range []int{first, second, 15} {
			frame := bytes.Repeat([]byte{0xa5}, size+2)
			dst := frame[1 : size+1]
			if size == 0 && offset == 0 {
				dst = nil
			}
			n, err := r.Read(dst)
			want := stream[offset : offset+size]
			offset += size
			calls := (offset + 6) / 7
			if n != size || err != nil || !bytes.Equal(dst, want) || source.calls != calls ||
				frame[0] != 0xa5 || frame[len(frame)-1] != 0xa5 {
				log.Fatalf("lengths (%d, %d), words %v, offset %d: Read = %x, %d, %v, calls %d; want %x, %d, nil, calls %d",
					first, second, words, offset, dst, n, err, source.calls, want, size, calls)
			}
			observations = append(observations, render(want, calls))
		}
		expected = append(expected, strings.Join(observations, " "))
	}

	boundaryLengths := []int{0, 1, 6, 7, 8, 13, 14, 15, 17}
	boundaryWords := [][7]uint64{
		{},
		{0x7f07060504030201, 0x6f17161514131211, math.MaxInt64, 0x7e26252423222120, 1, 255, 256},
	}
	for _, words := range boundaryWords {
		for _, first := range boundaryLengths {
			for _, second := range boundaryLengths {
				add(first, second, words)
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := randv2.New(randv2.NewPCG(seed, 0))
		for range 17_000 {
			var words [7]uint64
			for i := range words {
				words[i] = random.Uint64() & math.MaxInt64
			}
			add(random.IntN(18), random.IntN(18), words)
		}
	}
	for i, got := range check.LeanRows("godiff-rand-read", len(expected), strings.NewReader(input.String())) {
		if got != expected[i] {
			log.Fatalf("row %d: Lean = %q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("Rand.Read matched Go and the seven-byte stream specification on %d profiles\n", len(expected))
}

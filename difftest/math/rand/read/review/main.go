package main

import (
	"bytes"
	"fmt"
	"log"
	"math/rand"
)

type source struct{ calls int }

func (s *source) Seed(int64) { panic("unexpected Seed") }

func (s *source) Int63() int64 {
	words := [...]int64{0x7f07060504030201, 0x6f17161514131211}
	word := words[s.calls]
	s.calls++
	return word
}

func main() {
	src := new(source)
	r := rand.New(src)
	cases := []struct {
		want        []byte
		calls       int
		eightBytes  []byte
		freshBuffer []byte
	}{
		{nil, 0, nil, nil},
		{[]byte{1, 2, 3, 4, 5, 6}, 1, []byte{1, 2, 3, 4, 5, 6}, []byte{1, 2, 3, 4, 5, 6}},
		{[]byte{7, 17}, 2, []byte{7, 0x7f}, []byte{17, 18}},
	}
	var eightDifferences, freshDifferences int
	for _, c := range cases {
		out := make([]byte, len(c.want))
		n, err := r.Read(out)
		if n != len(c.want) || err != nil || !bytes.Equal(out, c.want) || src.calls != c.calls {
			log.Fatalf("Read = %x, %d, %v, calls %d; want %x, %d, nil, calls %d",
				out, n, err, src.calls, c.want, len(c.want), c.calls)
		}
		if !bytes.Equal(out, c.eightBytes) {
			eightDifferences++
		}
		if !bytes.Equal(out, c.freshBuffer) {
			freshDifferences++
		}
	}
	if eightDifferences != 1 || freshDifferences != 1 {
		log.Fatalf("mutant counts = %d and %d, want one each", eightDifferences, freshDifferences)
	}
	fmt.Println("Rand.Read controls distinguish eight-byte words and discarded pending bytes")
}

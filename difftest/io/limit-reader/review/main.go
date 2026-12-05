package main

import (
	"fmt"
	"io"
	"log"
	"math"
)

type probe []int

func (p probe) Read([]byte) (int, error) {
	p[0]++
	return 0, io.EOF
}

func main() {
	reader := probe{0}
	for _, count := range []int64{math.MinInt64, -1, 0, 1, math.MaxInt64} {
		a := io.LimitReader(reader, count).(*io.LimitedReader)
		b := io.LimitReader(reader, count).(*io.LimitedReader)
		for _, got := range []*io.LimitedReader{a, b} {
			stored, ok := got.R.(probe)
			if !ok || len(stored) != 1 || &stored[0] != &reader[0] || got.N != count {
				log.Fatalf("count %d: changed the stored reader or count (%#v)", count, got)
			}
		}
		if a == b || reader[0] != 0 {
			log.Fatalf("count %d: reused wrapper or read during construction", count)
		}
	}
	fmt.Println("10 constructions passed; clamping negative counts disagrees on 4")
}

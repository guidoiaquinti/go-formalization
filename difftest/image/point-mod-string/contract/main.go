package main

import (
	"fmt"
	"image"
	"math"
	"math/big"
	"os"
)

func main() {
	p := image.Pt(math.MinInt, 0)
	r := image.Rect(math.MaxInt-3, 0, math.MaxInt, 1)
	q := p.Mod(r)
	offset := new(big.Int).Sub(big.NewInt(int64(q.X)), big.NewInt(int64(p.X)))
	remainder := offset.Mod(offset, big.NewInt(int64(r.Dx())))
	fmt.Printf("%v.Mod(%v) = %v; x offset modulo width = %s; expected %v\n", p, r, q, remainder, r.Min)
	if !q.In(r) || remainder.Sign() != 0 {
		os.Exit(1)
	}
}

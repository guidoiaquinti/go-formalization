package main

import (
	"bufio"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	A, B  int
	X, Y  int64
	Lower bool
	Want  string
}

func expected(a, b int) (bool, string) {
	rank := [...]int{0, 1, 2, 2, 3, 4, 5, 6, 7}
	left, right := rank[a], rank[b]
	x, y := fmt.Sprintf("%d:0:0", a), fmt.Sprintf("%d:1:0", b)
	switch {
	case left == right:
		return false, x + "/" + y + "|-"
	case left < right:
		pair := x + "/" + x
		if left >= 3 {
			pair = fmt.Sprintf("%d:0:1/", b) + y
		}
		return true, pair + "|" + pair
	default:
		pair := y + "/" + y
		if right >= 3 {
			pair = x + fmt.Sprintf("/%d:1:1", a)
		}
		return false, pair + "|-"
	}
}

func main() {
	f, err := os.CreateTemp("", "golean-constant-match-*")
	must(err)
	defer os.Remove(f.Name())
	w := bufio.NewWriter(f)
	enc := gob.NewEncoder(w)
	compare := func(label string, rows []fixture) {
		var input strings.Builder
		for i := range rows {
			c := &rows[i]
			c.Lower, c.Want = expected(c.A, c.B)
			lower := 0
			if c.Lower {
				lower = 1
			}
			fmt.Fprintln(&input, c.A, c.B, lower)
			must(enc.Encode(c))
		}
		for i, got := range check.LeanRows("godiff-go-constant-match", len(rows), strings.NewReader(input.String())) {
			if got != rows[i].Want {
				log.Fatalf("%s row %+v gave %q", label, rows[i], got)
			}
		}
		fmt.Printf("%s: %d representation matching rows\n", label, len(rows))
	}
	var fixed []fixture
	for a := range 9 {
		for b := range 9 {
			for _, x := range []int64{-1 << 63, -1, 0, 1, 1<<63 - 1} {
				fixed = append(fixed, fixture{A: a, B: b, X: x, Y: ^x})
			}
		}
	}
	compare("fixed", fixed)
	ranks := [...]int{0, 1, 2, 2, 3, 4, 5, 6, 7}
	var ordered [][2]int
	for a := range ranks {
		for b := range ranks {
			if ranks[a] < ranks[b] {
				ordered = append(ordered, [2]int{a, b})
			}
		}
	}
	for _, seed := range []int64{17, 2718, 65537} {
		r := rand.New(rand.NewSource(seed))
		for block := range 4 {
			rows := make([]fixture, 5000)
			for i := range rows {
				rows[i] = fixture{A: r.Intn(9), B: r.Intn(9), X: int64(r.Uint64()), Y: int64(r.Uint64())}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
			for i := range rows {
				pair := ordered[r.Intn(len(ordered))]
				rows[i] = fixture{A: pair[0], B: pair[1], X: int64(r.Uint64()), Y: int64(r.Uint64())}
			}
			compare(fmt.Sprintf("lower-only seed=%d block=%d", seed, block), rows)
		}
	}
	must(w.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_CONSTANT_MATCH", f.Name()))
	must(check.TestInPackage("go/constant", "TestGoLeanConstantMatch", "difftest/go/constant/match/testdata/match_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

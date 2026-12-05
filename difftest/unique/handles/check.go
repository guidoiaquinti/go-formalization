package main

import (
	"bytes"
	"fmt"
	"log"
	"math"
	"math/rand/v2"
	"runtime"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
	"unique"
)

type testCase struct {
	mode int
	x, y uint64
}

func zeroPanics[T comparable]() (panics bool) {
	defer func() {
		if recovered := recover(); recovered != nil {
			if _, ok := recovered.(runtime.Error); !ok {
				panic(recovered)
			}
			panics = true
		}
	}()
	var zero unique.Handle[T]
	_ = zero.Value()
	return false
}

func handles[T comparable](x, y T, render func(T) uint64) string {
	a, b, again := unique.Make(x), unique.Make(y), unique.Make(x)
	if (a == b) != (x == y) || (a == again) != (x == x) {
		log.Fatalf("unexpected canonical identities for %v and %v", x, y)
	}
	return fmt.Sprintf("%t|%t|%d,%d,%d|%t", a == b, a == again,
		render(a.Value()), render(b.Value()), render(again.Value()), zeroPanics[T]())
}

func observe(tc testCase, serial int) string {
	switch tc.mode {
	case 0:
		// Different backing allocations for equal bytes.
		return handles(string([]byte{byte(tc.x)}), string([]byte{byte(tc.y)}),
			func(v string) uint64 { return uint64(v[0]) })
	case 1:
		type keyedFloat struct {
			serial int
			value  float64
		}
		return handles(keyedFloat{serial, math.Float64frombits(tc.x)},
			keyedFloat{serial, math.Float64frombits(tc.y)},
			func(v keyedFloat) uint64 { return math.Float64bits(v.value) })
	case 2:
		type keyedPointer struct {
			label [2]string
			value *uint64
		}
		x, y := new(uint64), new(uint64)
		*x, *y = tc.x, tc.y
		if tc.x == tc.y {
			y = x
		}
		label := [2]string{"a", "b"}
		return handles(keyedPointer{label, x}, keyedPointer{label, y}, func(v keyedPointer) uint64 {
			if v.label != label || v.value != x && v.value != y {
				log.Fatalf("Value did not preserve the struct's shallow fields")
			}
			return *v.value
		})
	default:
		return handles(struct{}{}, struct{}{}, func(struct{}) uint64 { return 0 })
	}
}

func main() {
	var input bytes.Buffer
	var cases []testCase
	add := func(mode int, x, y uint64) {
		fmt.Fprintf(&input, "%d %d %d\n", mode, x, y)
		cases = append(cases, testCase{mode, x, y})
	}
	fixed := []uint64{0, 1, 1 << 63, 0x7ff0000000000000, 0x7ff8000000000001, 0x7ff8000000000002, ^uint64(0)}
	for mode := range 4 {
		for _, x := range fixed {
			for _, y := range fixed {
				add(mode, x, y)
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			x, y := random.Uint64(), random.Uint64()
			if random.IntN(2) == 0 {
				y = x
			}
			add(random.IntN(4), x, y)
		}
	}
	for i, lean := range check.LeanRows("godiff-unique-handles", len(cases), &input) {
		if got := observe(cases[i], i); got != lean {
			log.Fatalf("case %d %+v: Go %s, Lean %s", i, cases[i], got, lean)
		}
	}
	fmt.Printf("Go and Lean matched unique.Make and Handle.Value on %d cases\n", len(cases))
}

package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math"
	"math/rand"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Operation, Where, Index, StackCap, NameCap, ByteCap, NamespaceCap int
	Stack                                                             []uint64
	Last                                                              uint64
	Ends                                                              []int
	Local, Remote                                                     []byte
	Want                                                              string
}

const object = uint64(1) << 63

var names = []string{"", "x/y", "~z", "😀", "a\x00b", "雪", "\xff", "a\nb", "/a~"}
var quoted = []string{`""`, `"x/y"`, `"~z"`, `"\uD83D\uDE00"`, `"a\u0000b"`, `"雪"`, "\"\xff\"", `"a\nb"`, `"\/a~"`}

func build(op, relative, index int, words []uint64, style int) fixture {
	c := fixture{Operation: op, Where: relative, Index: index, StackCap: len(words) + style%11,
		NamespaceCap: style % 14, Stack: words[:len(words)-1], Last: words[len(words)-1],
		Remote: bytes.Repeat([]byte{' '}, style%5)}
	var objects int
	for _, e := range words[1:] {
		if e&object != 0 {
			objects++
		}
	}
	copied := style % (objects + 1)
	if op == 0 {
		copied = objects
	}
	for i := range objects {
		n := (style + i) % len(names)
		if i < copied {
			c.Local = append(c.Local, names[n]...)
			c.Ends = append(c.Ends, len(c.Local))
		} else if i == objects-1 && style%7 == 1 {
			c.Ends = append(c.Ends, math.MinInt)
		} else {
			text := []byte(quoted[n])
			if (style+i)%2 == 1 {
				text[0] = '#'
			}
			c.Ends = append(c.Ends, ^len(c.Remote))
			c.Remote = append(c.Remote, text...)
			c.Remote = append(c.Remote, ':', ' ')
		}
	}
	c.NameCap, c.ByteCap = len(c.Ends)+style%7, len(c.Local)+style%7
	for key, cap := range []*int{&c.StackCap, &c.NameCap, &c.ByteCap, &c.NamespaceCap} {
		if style%11 == key {
			*cap += 1025
		}
	}
	return c
}

func main() {
	var cases []fixture
	for op := range 6 {
		for _, relative := range []int{-99, -1, 0, 1, 99} {
			for _, first := range []uint64{0, 1, 2, object, object | 1, object | 2} {
				for _, last := range []uint64{0, 1, 2, (1 << 61) - 1, object, object | 1, object | 2, object | (1 << 61) - 1} {
					for style := range 11 {
						cases = append(cases, build(op, relative, style%6-1, []uint64{12, first, last}, style))
					}
				}
			}
			cases = append(cases, build(op, relative, 0, []uint64{7}, 6))
		}
	}
	for _, caps := range [][4]int{{-1, -1, -1, -1}, {0, 0, 0, 0}, {1024, 64, 1024, 1024}, {1025, 65, 1025, 1025}} {
		cases = append(cases, fixture{Operation: 5, StackCap: caps[0], NameCap: caps[1], ByteCap: caps[2], NamespaceCap: caps[3]})
	}
	fixed := len(cases)
	for _, seed := range []int64{17, 2718, 65537} {
		r := rand.New(rand.NewSource(seed))
		for i := range 20_000 {
			words := make([]uint64, 1+r.Intn(9))
			for j := range words {
				words[j] = r.Uint64()
				if i%5 == 0 {
					words[j] = words[j]>>61<<61 | uint64(r.Intn(3))
				}
			}
			cases = append(cases, build(i%6, r.Intn(11)-5, r.Intn(len(words)+3)-1, words, r.Intn(1024)))
		}
	}
	var input bytes.Buffer
	for _, c := range cases {
		fmt.Fprintf(&input, "%d %d %d %d %d %d %d %d %d %d %d", c.Operation, c.Where, c.Index, c.StackCap,
			c.NameCap, c.ByteCap, c.NamespaceCap, len(c.Stack), len(c.Ends), len(c.Local), c.Last)
		for _, v := range c.Stack {
			fmt.Fprint(&input, " ", v)
		}
		for _, v := range c.Ends {
			fmt.Fprint(&input, " ", v)
		}
		for _, data := range [][]byte{c.Local, c.Remote} {
			for _, v := range data {
				fmt.Fprint(&input, " ", v)
			}
		}
		input.WriteByte('\n')
	}
	for i, row := range check.LeanRows("godiff-jsontext-stack-pointer", len(cases), &input) {
		cases[i].Want = row
	}
	f, err := os.CreateTemp("", "jsontext-stack-pointer-*.gob")
	must(err)
	defer os.Remove(f.Name())
	must(gob.NewEncoder(f).Encode(cases))
	must(f.Close())
	must(os.Setenv("GOLEAN_JSONTEXT_STACK_POINTER", f.Name()))
	must(check.TestInPackage("encoding/json/jsontext", "TestGoLeanJSONStackPointers",
		"difftest/encoding/json/jsontext/stack-pointer/testdata/pointer_test.go"))
	fmt.Printf("%d stack pointer observations, including %d boundaries and seeds 17, 2718, 65537\n", len(cases), fixed)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

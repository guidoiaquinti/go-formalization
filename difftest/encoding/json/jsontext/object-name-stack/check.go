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
	Operation, Index, EndCapacity, ByteCapacity int
	Offsets                                     []int
	Local, Extra                                []byte
	Want                                        string
}

var spellings = []string{`"alpha"`, `""`, `"a/b~c"`, `"x\t\n\u001f"`, `"\uD83D\uDE00"`,
	`"\uD800"`, `"雪"`, `"\u0062"`, "\"invalid\xffbytes\""}

func namesFixture(op, names, pending, flags, seed int) fixture {
	c := fixture{Operation: op, Index: seed%13 - 2}
	if op == 5 {
		c.Index = seed * 1777
	}
	copied := names - pending
	for i := range copied {
		c.Local = append(c.Local, []byte(spellings[(seed+i)%len(spellings)])[1:len(spellings[(seed+i)%len(spellings)])-1]...)
		c.Offsets = append(c.Offsets, len(c.Local))
	}
	if flags&4 != 0 {
		c.Local = append(c.Local, 0xff, 0)
	}
	c.Extra = bytes.Repeat([]byte{'Z'}, flags%3)
	for i := range pending {
		if i == pending-1 && flags&2 != 0 {
			c.Offsets = append(c.Offsets, math.MinInt)
			break
		}
		encoded := []byte(spellings[(seed+i+copied)%len(spellings)])
		if (flags+i)%2 != 0 {
			encoded[0] = '#'
		}
		c.Offsets = append(c.Offsets, ^len(c.Extra))
		c.Extra = append(c.Extra, encoded...)
		c.Extra = append(c.Extra, ' ', ':', ' ')
	}
	c.EndCapacity = len(c.Offsets) + 1 + flags%4
	c.ByteCapacity = len(c.Local) + 1 + flags%7
	if flags&8 != 0 {
		c.EndCapacity += 65
		c.ByteCapacity += 1025
	}
	return c
}

func main() {
	var cases []fixture
	for op := range 10 {
		for _, names := range []int{0, 1, 2, 3, 7, 16} {
			for pending := 0; pending <= names; pending++ {
				for flags := range 16 {
					cases = append(cases, namesFixture(op, names, pending, flags, 17+op+names))
				}
			}
		}
	}
	for _, ends := range []int{-1, 0, 63, 64, 65} {
		for _, data := range []int{-1, 0, 1023, 1024, 1025} {
			cases = append(cases, fixture{EndCapacity: ends, ByteCapacity: data})
		}
	}
	fixed := len(cases)
	for _, seed := range []int64{17, 2718, 65537} {
		r := rand.New(rand.NewSource(seed))
		for i := range 20_000 {
			count := r.Intn(12)
			c := namesFixture(i%10, count, r.Intn(count+1), r.Intn(16), r.Intn(2048))
			if c.Operation == 6 && i%3 == 0 {
				c.Extra = make([]byte, r.Intn(70))
				r.Read(c.Extra)
			}
			cases = append(cases, c)
		}
	}
	var in bytes.Buffer
	for _, c := range cases {
		fmt.Fprintf(&in, "%d %d %d %d %d %d", c.Operation, c.Index, c.EndCapacity, c.ByteCapacity, len(c.Offsets), len(c.Local))
		for _, v := range c.Offsets {
			fmt.Fprint(&in, " ", v)
		}
		for _, content := range [][]byte{c.Local, c.Extra} {
			for _, b := range content {
				fmt.Fprint(&in, " ", b)
			}
		}
		in.WriteByte('\n')
	}
	for i, row := range check.LeanRows("godiff-jsontext-object-name-stack", len(cases), &in) {
		cases[i].Want = row
	}
	f, err := os.CreateTemp("", "jsontext-object-name-stack-*.gob")
	must(err)
	defer os.Remove(f.Name())
	must(gob.NewEncoder(f).Encode(cases))
	must(f.Close())
	must(os.Setenv("GOLEAN_JSONTEXT_OBJECT_NAMES", f.Name()))
	must(check.TestInPackage("encoding/json/jsontext", "TestGoLeanObjectNames",
		"difftest/encoding/json/jsontext/object-name-stack/testdata/names_test.go"))
	fmt.Printf("%d object name operations, including %d boundaries and seeds 17, 2718, 65537\n", len(cases), fixed)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

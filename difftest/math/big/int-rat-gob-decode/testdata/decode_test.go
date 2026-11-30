package big

import (
	"bufio"
	"encoding/gob"
	"errors"
	"fmt"
	"io"
	"os"
	"runtime"
	"slices"
	"testing"
)

func TestGoLeanIntRatGobDecode(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_INT_RAT_GOB"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	dec := gob.NewDecoder(bufio.NewReader(file))
	describe := func(i *Int) string {
		if i == nil {
			return "-"
		}
		return fmt.Sprintf("%t:%s", i.neg, (&Int{abs: i.abs}).String())
	}
	observe := func(nilReceiver bool, decode func() error) (msg string) {
		defer func() {
			if recovered := recover(); recovered != nil {
				if _, ok := recovered.(runtime.Error); !nilReceiver || !ok {
					panic(recovered)
				}
				msg = "panic"
			}
		}()
		if err := decode(); err != nil {
			return err.Error()
		}
		return ""
	}
	for row := 0; ; row++ {
		var c struct {
			Seed  int
			Bytes []byte
			Want  string
		}
		err := dec.Decode(&c)
		if errors.Is(err, io.EOF) && row > 0 {
			t.Logf("%d pinned Int and Rat Gob cases", row)
			return
		}
		if err != nil {
			t.Fatal(err)
		}
		var i *Int
		var r *Rat
		if c.Seed != 2 {
			i, r = new(Int), new(Rat)
			if c.Seed == 1 {
				*i = Int{neg: true, abs: nat{37}}
				*r = Rat{a: Int{neg: true, abs: nat{37}}, b: Int{neg: true, abs: nat{19}}}
			}
		}
		old := slices.Clone(c.Bytes)
		imsg := observe(i == nil, func() error { return i.GobDecode(c.Bytes) })
		rmsg := observe(r == nil, func() error { return r.GobDecode(c.Bytes) })
		rd := "-"
		if r != nil {
			rd = describe(&r.a) + "/" + describe(&r.b)
		}
		got := describe(i) + "|" + imsg + ";" + rd + "|" + rmsg
		if got != c.Want || !slices.Equal(c.Bytes, old) {
			t.Fatalf("row %d input %x: got %q want %q", row, old, got, c.Want)
		}
	}
}

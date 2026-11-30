package big

import (
	"bufio"
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"testing"
)

func TestGoLeanIntCombin(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_INT_COMBIN"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(bufio.NewReader(f))
	for i := 0; ; i++ {
		var c struct {
			A, B, N, K   int64
			U, V         uint64
			Radicand     string
			Alias, Stack bool
			Want         string
		}
		if err := dec.Decode(&c); err != nil {
			if err == io.EOF && i > 0 {
				t.Logf("%d pinned integer arithmetic rows", i)
				return
			}
			t.Fatal(err)
		}
		x, ok := new(Int).SetString(c.Radicand, 10)
		if !ok {
			t.Fatalf("invalid radicand %q", c.Radicand)
		}
		receiver := NewInt(-411)
		if receiver.MulRange(c.A, c.B) != receiver {
			t.Fatal("MulRange returned a different receiver")
		}
		signed := receiver.String()
		if receiver.Binomial(c.N, c.K) != receiver {
			t.Fatal("Binomial returned a different receiver")
		}
		binomial := receiver.String()
		z := NewInt(411)
		if c.Alias {
			z = x
		}
		before := z.String()
		var panicValue any
		func() {
			defer func() { panicValue = recover() }()
			if z.Sqrt(x) != z {
				t.Fatal("Sqrt returned a different receiver")
			}
		}()
		sqrt := z.String()
		if panicValue != nil {
			message, ok := panicValue.(string)
			if !ok || before != sqrt {
				t.Fatalf("Sqrt panic=%v and receiver %s became %s", panicValue, before, sqrt)
			}
			sqrt = message
		}
		if !c.Alias && c.Radicand != x.String() {
			t.Fatal("Sqrt mutated a distinct source")
		}
		var stk *stack
		if c.Stack {
			stk = getStack()
		}
		natProduct := nat{411}.mulRange(stk, c.U, c.V)
		unsigned := (&Int{abs: natProduct}).String()
		natRoot := "-"
		rad, _ := new(Int).SetString(c.Radicand, 10)
		if !rad.neg {
			dest := nat{411}
			if c.Alias {
				dest = rad.abs
			}
			natRoot = (&Int{abs: dest.sqrt(stk, rad.abs)}).String()
			if !c.Alias && rad.String() != c.Radicand {
				t.Fatal("nat.sqrt mutated a distinct input")
			}
		}
		if stk != nil {
			stk.free()
		}
		if got := fmt.Sprintf("%s|%s|%s|%s|%s", signed, unsigned, binomial, sqrt, natRoot); got != c.Want {
			t.Fatalf("row %d %+v yielded %q", i, c, got)
		}
	}
}

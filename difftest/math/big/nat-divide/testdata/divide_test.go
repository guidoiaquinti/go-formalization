package big

import (
	"bufio"
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"testing"
)

func TestGoLeanNatDivide(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_NAT_DIVIDE"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(bufio.NewReader(f))
	parse := func(s string) nat {
		x, ok := new(Int).SetString(s, 10)
		if !ok {
			t.Fatal(s)
		}
		return x.abs
	}
	store := func(old string, capacity, nilBit int) nat {
		if nilBit != 0 {
			return nil
		}
		out := make(nat, capacity)
		copy(out, parse(old))
		return out
	}
	text := func(x nat) string { return (&Int{abs: x.norm()}).String() }
	code := func(value bool) int {
		if value {
			return 1
		}
		return 0
	}
	wire := func(out, old nat) string {
		reused := cap(out) == 0 && cap(old) == 0 || alias(out, old)
		return fmt.Sprintf("%d:%d:%d:%d:%s:%s", len(out), cap(out), code(out == nil), code(reused), text(out[:cap(out)]), text(old))
	}
	stk := getStack()
	defer stk.free()
	direct := 0
	for row := 0; ; row++ {
		var c struct {
			U, V, Q, R, Want             string
			M, N, QCap, RCap, QNil, RNil int
			Stack                        bool
		}
		if err := dec.Decode(&c); err != nil {
			if err == io.EOF && row > 0 {
				t.Logf("%d pinned natural division rows, %d direct large", row, direct)
				return
			}
			t.Fatal(err)
		}
		u, v := parse(c.U), parse(c.V)
		if len(u) != c.M || len(v) != c.N || len(v) == 0 {
			t.Fatal("invalid normalized fixture")
		}
		beforeU, beforeV := slices.Clone(u), slices.Clone(v)
		q, r := store(c.Q, c.QCap, c.QNil), store(c.R, c.RCap, c.RNil)
		var supplied *stack
		if c.Stack {
			supplied = stk
		}
		outQ, outR := q[:len(q)/2].div(supplied, r[:len(r)/2], u, v)
		actual := []string{wire(outQ, q) + "/" + wire(outR, r), "-"}
		if !slices.Equal(beforeU, u) || !slices.Equal(beforeV, v) {
			t.Fatal("division changed source")
		}
		if len(v) > 1 && u.cmp(v) >= 0 {
			direct++
			q, r = store(c.Q, c.QCap, c.QNil), store(c.R, c.RCap, c.RNil)
			outQ, outR = q[:len(q)/2].divLarge(stk, r[:len(r)/2], u, v)
			actual[1] = wire(outQ, q) + "/" + wire(outR, r)
		}
		if !slices.Equal(beforeU, u) || !slices.Equal(beforeV, v) {
			t.Fatal("large division changed source")
		}
		if got := strings.Join(actual, "|"); got != c.Want {
			t.Fatalf("row %d %+v: pinned Go gave %q", row, c, got)
		}
	}
}

package big

import (
	"bufio"
	"encoding/gob"
	"io"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanNatDivInternal(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_NAT_DIV_INTERNAL"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	d := gob.NewDecoder(bufio.NewReader(f))
	stk := getStack()
	defer stk.free()
	parse := func(text string) nat {
		n, ok := new(Int).SetString(text, 10)
		if !ok {
			t.Fatal(text)
		}
		return n.abs
	}
	value := func(words nat) string { return (&Int{abs: words.norm()}).String() }
	const guard Word = 73
	for row := 0; ; row++ {
		var c struct {
			U, V, Want string
			M, N       int
			Pair       [4]uint64
		}
		if err := d.Decode(&c); err != nil {
			if err == io.EOF && row > 0 {
				t.Logf("%d pinned natural division work rows", row)
				return
			}
			t.Fatal(err)
		}
		dividend, divisor := parse(c.U), parse(c.V)
		if len(divisor) != c.N || c.N < 2 || c.M < c.N || len(dividend) > c.M || divisor[c.N-1]>>(_W-1) != 1 {
			t.Fatal("invalid normalized work fixture")
		}
		var got []string
		for _, call := range []func(nat, *stack, nat, nat){nat.divBasic, nat.divRecursive} {
			qLen := c.M - c.N + 1
			q, u, v := make(nat, qLen+2), make(nat, c.M+2), make(nat, c.N+2)
			for i := range q {
				q[i] = 17
			}
			copy(u, dividend)
			copy(v, divisor)
			q[qLen], q[qLen+1] = guard, guard+1
			u[c.M], u[c.M+1] = guard, guard+1
			v[c.N], v[c.N+1] = guard, guard+1
			call(q[:qLen], stk, u[:c.M], v[:c.N])
			for _, tail := range []nat{q[qLen:], u[c.M:], v[c.N:]} {
				if tail[0] != guard || tail[1] != guard+1 {
					t.Fatal("changed spare work backing")
				}
			}
			if !slices.Equal(v[:c.N], divisor) {
				t.Fatal("changed divisor input")
			}
			got = append(got, value(q[:qLen])+":"+value(u[:c.M]))
		}
		p := c.Pair
		got = append(got, strconv.FormatBool(greaterThan(Word(p[0]), Word(p[1]), Word(p[2]), Word(p[3]))))
		if actual := strings.Join(got, "|"); actual != c.Want {
			t.Fatalf("row %d %+v: pinned Go gave %q", row, c, actual)
		}
	}
}

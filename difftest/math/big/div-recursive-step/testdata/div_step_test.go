package big

import (
	"encoding/gob"
	"io"
	"os"
	"slices"
	"testing"
)

type divStepFixture struct {
	U, V, Z, Want         string
	UWords, QWords, Depth int
}

func TestGoLeanDivRecursiveStep(t *testing.T) {
	const threshold = 40
	if divRecursiveThreshold != threshold {
		t.Fatalf("unexpected recursive threshold %d", divRecursiveThreshold)
	}
	file, err := os.Open(os.Getenv("GOLEAN_BIG_DIV_RECURSIVE_STEP"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	stk := getStack()
	defer stk.free()
	scratch := stk.nat(5)
	copy(scratch, []Word{101, 102, 103})
	mark := stk.save()
	parse := func(text string) nat {
		value, ok := new(Int).SetString(text, 10)
		if !ok || value.Sign() < 0 {
			t.Fatalf("invalid natural %q", text)
		}
		return value.abs
	}
	withGuard := func(value nat, size int) nat {
		raw := make(nat, size+1)
		copy(raw, value)
		raw[size] = 173
		return raw
	}
	decimal := func(value nat) string { return (&Int{abs: value.norm()}).String() }
	decoder := gob.NewDecoder(file)
	rows := 0
	for {
		var row divStepFixture
		if err := decoder.Decode(&row); err != nil {
			if err == io.EOF {
				break
			}
			t.Fatal(err)
		}
		rows++
		dividend, divisor, destination := parse(row.U), parse(row.V), parse(row.Z)
		if len(divisor) < 2 || divisor[len(divisor)-1]>>(_W-1) != 1 || len(dividend) > row.UWords || len(destination) > row.QWords {
			t.Fatalf("invalid recursive division fixture %+v", row)
		}
		u, v := withGuard(dividend, row.UWords), withGuard(divisor, len(divisor))
		q := withGuard(destination, row.QWords)
		q[:row.QWords].divRecursiveStep(stk, u[:row.UWords], v[:len(divisor)], row.Depth)
		if q[row.QWords] != 173 || u[row.UWords] != 173 || v[len(divisor)] != 173 {
			t.Fatalf("row %+v modified spare backing", row)
		}
		if !slices.Equal(v[:len(divisor)], divisor) || stk.save() != mark || !slices.Equal(stk.si.w[:3], []Word{101, 102, 103}) {
			t.Fatalf("row %+v modified divisor or live stack", row)
		}
		if actual := decimal(q[:row.QWords]) + "|" + decimal(u[:row.UWords]); actual != row.Want {
			t.Fatalf("row %+v: Go %s", row, actual)
		}
	}
	if rows == 0 {
		t.Fatal("no recursive division step rows")
	}
	t.Logf("compared %d recursive division step rows", rows)
}

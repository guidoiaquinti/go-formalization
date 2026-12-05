package types

import (
	"bufio"
	"fmt"
	"go/token"
	"math"
	"math/big"
	"math/rand/v2"
	"os"
	"strconv"
	"testing"
)

func TestGoLeanTypesCmpPos(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_TYPES_CMP_POS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := bufio.NewWriter(f)
	half := new(big.Int).Lsh(big.NewInt(1), strconv.IntSize-1)
	modulus := new(big.Int).Lsh(big.NewInt(1), strconv.IntSize)
	add := func(p, q token.Pos) {
		t.Helper()
		expected := new(big.Int).Sub(big.NewInt(int64(p)), big.NewInt(int64(q)))
		expected.Add(expected, half)
		expected.Mod(expected, modulus)
		expected.Sub(expected, half)
		got := cmpPos(p, q)
		if int64(got) != expected.Int64() {
			t.Fatalf("cmpPos(%d, %d) = %d, want %s", p, q, got, expected)
		}
		fmt.Fprintf(rows, "%d %d %d|%d\n", strconv.IntSize, p, q, got)
	}
	files := token.NewFileSet()
	z := files.AddFile("z.go", -1, 4)
	a := files.AddFile("a.go", -1, 7)
	x, y := a.Pos(0), z.Pos(0)
	if got := cmpPos(x, y); got != 5 {
		t.Fatalf("cmpPos(a.go:%d, z.go:%d) = %d, pinned result is 5", x, y, got)
	}
	t.Logf("cross-file pinned behavior: cmpPos(a.go:%d, z.go:%d) = %d", x, y, cmpPos(x, y))
	positions := []token.Pos{
		math.MinInt, math.MinInt + 1, -1, token.NoPos, z.Pos(0), z.Pos(z.Size()),
		a.Pos(0), a.Pos(a.Size()), math.MaxInt - 1, math.MaxInt,
	}
	for _, p := range positions {
		for _, q := range positions {
			add(p, q)
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for i := range 20000 {
			p, q := int(random.Uint64()), int(random.Uint64())
			if i%2 == 0 {
				p &= math.MaxInt
				q &= math.MaxInt
			}
			add(token.Pos(p), token.Pos(q))
		}
	}
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}

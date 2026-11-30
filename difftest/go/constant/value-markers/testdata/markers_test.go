package constant

import (
	"bufio"
	"encoding/gob"
	"fmt"
	"io"
	"math/big"
	"os"
	"strconv"
	"strings"
	"testing"
)

type markerFixture struct {
	X, Y   int64
	B, Nil bool
	Raw    []byte
	Want   string
}

// Each conversion also checks the concrete receiver's Go method set at compile time.
var _ = [...]Value{unknownVal{}, boolVal(false), (*stringVal)(nil), int64Val(0), ratVal{}, intVal{}, floatVal{}, complexVal{}}

func TestGoLeanValueMarkers(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_CONSTANT_MARKERS_ROWS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(bufio.NewReader(f))
	for row := 0; ; row++ {
		var c markerFixture
		if err := dec.Decode(&c); err != nil {
			if err == io.EOF && row != 0 {
				t.Logf("%d pinned rows per marker", row)
				return
			}
			t.Fatal(err)
		}
		var s *stringVal
		if !c.Nil {
			s = &stringVal{s: string(c.Raw)}
		}
		cancel := new(big.Int).Abs(big.NewInt(c.Y))
		cancel.Add(cancel, big.NewInt(1))
		fraction := ratVal{new(big.Rat).SetFrac(big.NewInt(c.X), cancel)}
		integer := intVal{new(big.Int).Lsh(big.NewInt(c.X), 64)}
		float := floatVal{new(big.Float).SetPrec(79).SetInt64(c.Y)}
		complex := complexVal{int64Val(c.X), int64Val(c.Y)}
		b, i := boolVal(c.B), int64Val(c.X)
		snapshot := func() string {
			sWire := "nil"
			if s != nil {
				if s.l != nil || s.r != nil {
					t.Fatal("marker changed the string tree")
				}
				sWire = markerBytes([]byte(s.s))
			}
			f, _ := float.val.Int(nil)
			return fmt.Sprintf("unit|%t|%s|%d|%s:%s|%s|%s:%d|%d:%d", bool(b), sWire, int64(i), fraction.val.Num(),
				fraction.val.Denom(), integer.val, f, float.val.Prec(), complex.re.(int64Val), complex.im.(int64Val))
		}
		before := snapshot()
		unknownVal{}.implementsValue()
		b.implementsValue()
		s.implementsValue()
		i.implementsValue()
		fraction.implementsValue()
		integer.implementsValue()
		float.implementsValue()
		complex.implementsValue()
		d := new(big.Int).Abs(big.NewInt(c.Y))
		d.Add(d, big.NewInt(1))
		gcd := new(big.Int).GCD(nil, nil, big.NewInt(c.X), d)
		n := new(big.Int).Quo(big.NewInt(c.X), gcd)
		d.Quo(d, gcd)
		str := "nil"
		if !c.Nil {
			str = markerBytes(c.Raw)
		}
		want := fmt.Sprintf("unit|%t|%s|%d|%s:%s|%s|%d:79|%d:%d", c.B, str, c.X, n, d, new(big.Int).Lsh(big.NewInt(c.X), 64), c.Y, c.X, c.Y)
		if got := snapshot(); got != before || got != want || got != c.Want {
			t.Fatalf("row %d: Go %q before %q Lean %q independent %q", row, got, before, c.Want, want)
		}
	}
}

func markerBytes(s []byte) string {
	out := make([]string, len(s))
	for i, b := range s {
		out[i] = strconv.Itoa(int(b))
	}
	return strings.Join(out, ",")
}

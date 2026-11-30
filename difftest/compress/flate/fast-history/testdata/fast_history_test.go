package flate

import (
	"encoding/gob"
	"fmt"
	"hash/fnv"
	"os"
	"strconv"
	"testing"
)

type fastHistoryFixture struct {
	Op, Capacity, Size, Current, Count, Salt, S, T int
	Source                                         []byte
	Want                                           string
}

func fastFixtureBytes(size, capacity, salt int) []byte {
	if capacity == 0 {
		return nil
	}
	buf := make([]byte, size, capacity)
	for i := range buf {
		buf[i] = byte(i%251 + 7*(i/251) + salt)
	}
	return buf
}

func describeFastHistory(g *fastGen) string {
	h := fnv.New32()
	h.Write(g.hist)
	return fmt.Sprintf("%d,%d,%d,%d", cap(g.hist), g.cur, len(g.hist), h.Sum32())
}

func runFastHistory(f fastHistoryFixture) (row string) {
	defer func() {
		if recover() != nil {
			row = "panic"
		}
	}()
	g := &fastGen{hist: fastFixtureBytes(f.Size, f.Capacity, f.Salt), cur: int32(f.Current)}
	switch f.Op {
	case 0:
		e := newFastEnc(f.Current)
		provider := e.(interface{ getFastGen() *fastGen })
		kind := map[string]int{
			"*flate.fastEncL1": 1, "*flate.fastEncL2": 2, "*flate.fastEncL3": 3,
			"*flate.fastEncL4": 4, "*flate.fastEncL5": 5, "*flate.fastEncL6": 6,
		}[fmt.Sprintf("%T", e)]
		return fmt.Sprintf("%d:%s", kind, describeFastHistory(provider.getFastGen()))
	case 1:
		src := fastFixtureBytes(f.Count, f.Count, f.Salt+101)
		offset := g.addBlock(src)
		return fmt.Sprintf("%d:%s", offset, describeFastHistory(g))
	case 2:
		g.reset()
		return describeFastHistory(g)
	case 3:
		if f.Current < 0 {
			g = nil
		}
		switch got := g.getFastGen(); {
		case got != g:
			return "changed receiver"
		case got == nil:
			return "nil"
		default:
			return strconv.Itoa(int(got.cur))
		}
	case 4:
		return strconv.Itoa(int(g.matchLenLimited(f.S, f.T, f.Source)))
	default:
		return strconv.Itoa(int(g.matchLenLong(f.S, f.T, f.Source)))
	}
}

func TestGoLeanFastHistory(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_FLATE_FAST_HISTORY"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var cases []fastHistoryFixture
	if err := gob.NewDecoder(f).Decode(&cases); err != nil {
		t.Fatal(err)
	}
	for i, c := range cases {
		if got := runFastHistory(c); got != c.Want {
			t.Fatalf("row %d op %d capacity %d size %d current %d count %d s %d t %d: Go %q, Lean %q", i, c.Op, c.Capacity, c.Size, c.Current, c.Count, c.S, c.T, got, c.Want)
		}
	}
	t.Logf("%d fast history observations agree", len(cases))
}

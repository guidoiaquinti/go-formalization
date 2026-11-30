package big

import (
	"bufio"
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"testing"
	"unsafe"
)

type storageFixture struct {
	Backing, Source []uint64
	Length, Request int
	Nil             bool
	Value           uint64
	Want            string
}

func storageWire(data nat) string {
	s := make([]string, len(data))
	for i, word := range data {
		s[i] = strconv.FormatUint(uint64(word), 10)
	}
	return strings.Join(s, ",")
}

func storageCompare(c storageFixture) string {
	makeWords := func(words []uint64) nat {
		out := make(nat, len(words))
		for i, w := range words {
			out[i] = Word(w)
		}
		return out
	}
	describe := func(call func(nat) nat) (out string) {
		b := makeWords(c.Backing)
		if c.Nil {
			b = nil
		}
		defer func() {
			if recover() != nil {
				out = "panic:" + storageWire(b)
			}
		}()
		result := call(b[:c.Length])
		reused := unsafe.SliceData(result) == unsafe.SliceData(b)
		return fmt.Sprintf("%d:%t:%t:%s:%s", len(result), result == nil, reused, storageWire(result[:cap(result)]), storageWire(b))
	}
	src := makeWords(c.Source)
	z := makeWords(c.Backing)[:c.Length]
	return strings.Join([]string{
		describe(func(n nat) nat { return n.make(c.Request) }),
		describe(func(n nat) nat { return n.set(src) }),
		describe(func(n nat) nat { return n.setWord(Word(c.Value)) }),
		describe(func(n nat) nat { return n.setUint64(c.Value) }),
		describe(nat.norm),
		strconv.Itoa(z.cmp(src)),
	}, "|")
}

func TestGoLeanNatStorage(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_NAT_STORAGE_ROWS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(bufio.NewReader(f))
	for row := 0; ; row++ {
		var c storageFixture
		err := dec.Decode(&c)
		if err == io.EOF && row > 0 {
			t.Logf("%d pinned native rows per declaration", row)
			return
		}
		if err != nil {
			t.Fatal(err)
		}
		if got := storageCompare(c); got != c.Want {
			t.Fatalf("row %d %+v: native %q oracle %q", row, c, got, c.Want)
		}
	}
}

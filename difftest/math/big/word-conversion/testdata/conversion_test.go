package big

import (
	"bufio"
	"bytes"
	"encoding/gob"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"testing"
)

func TestGoLeanWordConversion(t *testing.T) {
	oldLeaf := leafSize
	defer func() { leafSize = oldLeaf; cacheBase10.table = [64]divisor{} }()
	cacheBase10.table = [64]divisor{}
	file, err := os.Open(os.Getenv("GOLEAN_BIG_WORD_CONVERSION"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	dec := gob.NewDecoder(bufio.NewReader(file))
	stack := getStack()
	defer stack.free()
	for row := 0; ; row++ {
		var c struct {
			Base, Leaf, Words, OutSize int
			Value, Want                string
		}
		err := dec.Decode(&c)
		if errors.Is(err, io.EOF) && row > 0 {
			t.Logf("%d pinned word conversion rows", row)
			return
		}
		if err != nil {
			t.Fatal(err)
		}
		if leafSize != c.Leaf {
			leafSize = c.Leaf
			cacheBase10.table = [64]divisor{}
		}
		q, ok := new(Int).SetString(c.Value, 10)
		if !ok || len(q.abs) != c.Words {
			t.Fatalf("row %d: invalid magnitude length", row)
		}
		base := Word(c.Base)
		power, ndigits := maxPow(base)
		table := divisors(stack, c.Words, base, ndigits, power)
		repeat := divisors(stack, c.Words, base, ndigits, power)
		if (table == nil) != (repeat == nil) || len(table) != len(repeat) {
			t.Fatalf("row %d: table shape changed after repeat", row)
		}
		if len(table) > 0 {
			if shared := &table[0] == &repeat[0]; shared != (base == 10) {
				t.Fatalf("row %d: unexpected cache alias", row)
			}
		}
		entries := make([]string, len(table))
		for i, x := range table {
			entries[i] = fmt.Sprintf("%s:%d:%d", (&Int{abs: x.bbb}).String(), x.nbits, x.ndigits)
		}
		out := bytes.Repeat([]byte{'?'}, c.OutSize)
		q.abs.convertWords(stack, out, base, ndigits, power, table)
		got := strings.Join(entries, ",") + "|" + string(out)
		if got != c.Want {
			t.Fatalf("row %d: Go %q, Lean %q", row, got, c.Want)
		}
	}
}

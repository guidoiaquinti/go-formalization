package jsonwire

import (
	"bufio"
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanJSONWireLexical(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_JSONWIRE_LEXICAL"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	dec := gob.NewDecoder(bufio.NewReader(file))
	octets := func(raw []byte) string {
		cells := make([]string, len(raw))
		for i, b := range raw {
			cells[i] = strconv.Itoa(int(b))
		}
		return strings.Join(cells, ",")
	}
	for row := 0; ; row++ {
		var c struct {
			Bytes           []byte
			Allocated       bool
			Suffix          byte
			Flags, Incoming uint
			Want            string
		}
		if err := dec.Decode(&c); err == io.EOF {
			return
		} else if err != nil {
			t.Fatal(err)
		}
		if c.Bytes == nil && c.Allocated {
			c.Bytes = make([]byte, 0, 1)
		}
		b := c.Bytes
		remaining, single := TrimSuffixWhitespace(b), TrimSuffixByte(b, c.Suffix)
		for _, out := range [][]byte{remaining, single} {
			if (out == nil) != (b == nil) || cap(out) != cap(b) ||
				len(out) > 0 && &out[0] != &b[0] {
				t.Fatal("trim did not preserve the input slice origin")
			}
		}
		flags := ValueFlags(c.Flags)
		verbatim, canonical := flags.IsVerbatim(), flags.IsCanonical()
		flags.Join(ValueFlags(c.Incoming))
		got := fmt.Sprintf("%s|%d|%t|%s|%d|%d|%d|%d|%t|%d|%t|%t",
			octets(remaining), ConsumeWhitespace(b), HasSuffixByte(b, c.Suffix), octets(single),
			ConsumeNull(b), ConsumeFalse(b), ConsumeTrue(b), ConsumeSimpleString(b), NeedEscape(b),
			flags, verbatim, canonical)
		if got != c.Want {
			t.Fatalf("row %d input %x: Go %q, Lean %q", row, b, got, c.Want)
		}
	}
}

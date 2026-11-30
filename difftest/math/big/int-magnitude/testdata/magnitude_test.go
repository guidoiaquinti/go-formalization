package big

import (
	"bytes"
	"encoding/gob"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanIntMagnitude(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_INT_MAGNITUDE"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	d := gob.NewDecoder(f)
	for i := 0; ; i++ {
		var c struct {
			Words               []uint64
			Raw                 []byte
			Count               int
			Negative, NilBuffer bool
			Want                string
		}
		if err := d.Decode(&c); err != nil {
			if err == io.EOF && i > 0 {
				t.Logf("%d pinned magnitude rows", i)
				return
			}
			t.Fatal(err)
		}
		var input []Word
		if len(c.Words) != 0 || !c.Negative {
			input = make([]Word, len(c.Words), len(c.Words)+2)
		}
		for j, w := range c.Words {
			input[j] = Word(w)
		}
		x := NewInt(-71)
		if x.SetBits(input) != x || x.neg {
			t.Fatal("SetBits failed to set unsigned receiver")
		}
		stored := x.Bits()
		if cap(stored) != cap(input) || (stored == nil) != (input == nil) {
			t.Fatal("Bits or SetBits changed capacity")
		}
		if len(stored) > 0 {
			if &stored[0] != &input[0] {
				t.Fatal("Bits or SetBits lost shared storage")
			}
			old := stored[0]
			replacement := old ^ 1
			if replacement == 0 {
				replacement = 2
			}
			input[0] = replacement
			if x.Bits()[0] != replacement {
				t.Fatal("shared write was not visible")
			}
			input[0] = old
		}
		words := make([]string, len(stored))
		for j, w := range stored {
			words[j] = strconv.FormatUint(uint64(w), 10)
		}
		unsigned := x.String()
		x.neg = c.Negative && len(stored) > 0
		data := bytes.Clone(c.Raw)
		z := NewInt(-71)
		if z.SetBytes(data) != z || z.neg {
			t.Fatal("SetBytes failed to set unsigned receiver")
		}
		parsed := z.String()
		if len(data) > 0 {
			data[0] ^= 255
			if z.String() != parsed {
				t.Fatal("SetBytes retained input bytes")
			}
		}
		out := x.Bytes()
		encoded := hex.EncodeToString(out)
		xBefore := x.String()
		if out == nil {
			t.Fatal("Bytes returned nil for zero")
		}
		if len(out) > 0 {
			out[0] ^= 255
			if x.String() != xBefore {
				t.Fatal("Bytes changed source")
			}
		}
		var current, backing []byte
		if !c.NilBuffer {
			backing = bytes.Repeat([]byte{0xad}, c.Count+3)
			current = backing[:c.Count]
		}
		fills := func() (ok bool) {
			defer func() {
				if p := recover(); p != nil {
					if p != "math/big: buffer too small to fit value" {
						panic(p)
					}
				}
			}()
			got := x.FillBytes(current)
			if len(got) != len(current) || cap(got) != cap(current) || (got == nil) != (current == nil) {
				t.Fatal("changed buffer shape")
			}
			if len(got) > 0 && &got[0] != &current[0] {
				t.Fatal("changed buffer identity")
			}
			return true
		}
		ok := fills()
		if backing != nil && !bytes.Equal(backing[c.Count:], []byte{0xad, 0xad, 0xad}) {
			t.Fatal("wrote beyond view")
		}
		if got := fmt.Sprintf("%s|%s|%s|%s|%t:%x", strings.Join(words, ","), unsigned, parsed, encoded, ok, current); got != c.Want {
			t.Fatalf("row %d %+v gave %q", i, c, got)
		}
	}
}

package big

import (
	"bytes"
	"encoding/gob"
	"encoding/hex"
	"io"
	"os"
	"strings"
	"testing"
)

func TestGoLeanIntText(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_INT_TEXT"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	d := gob.NewDecoder(f)
	guard := func(run func() []byte) (out string) {
		defer func() {
			if p := recover(); p != nil {
				if p != "invalid base" {
					panic(p)
				}
				out = "panic:invalid base"
			}
		}()
		return hex.EncodeToString(run())
	}
	for row := 0; ; row++ {
		var c struct {
			Value          string
			Base, Capacity int
			Nil            bool
			Prefix         []byte
			Want           string
		}
		if err := d.Decode(&c); err != nil {
			if err == io.EOF && row > 0 {
				t.Logf("%d pinned Int text rows", row)
				return
			}
			t.Fatal(err)
		}
		n, ok := new(Int).SetString(c.Value, 10)
		if !ok {
			t.Fatal(c.Value)
		}
		x := n
		if c.Nil {
			x = nil
		}
		testAppend := func(run func([]byte) []byte) string {
			back := bytes.Repeat([]byte{0xad}, len(c.Prefix)+c.Capacity)
			copy(back, c.Prefix)
			q := guard(func() []byte {
				put := run(back[:len(c.Prefix)])
				if len(put) <= len(back) && len(put) > 0 && &put[0] != &back[0] {
					t.Fatal("append failed to use available capacity")
				}
				if len(put) > len(back) && !bytes.Equal(back[len(c.Prefix):], bytes.Repeat([]byte{0xad}, c.Capacity)) {
					t.Fatal("new backing also changed old backing")
				}
				if len(put) <= len(back) && !bytes.Equal(back[len(put):], bytes.Repeat([]byte{0xad}, len(back)-len(put))) {
					t.Fatal("append changed spare bytes")
				}
				return put
			})
			if !bytes.Equal(back[:len(c.Prefix)], c.Prefix) {
				t.Fatal("prefix changed")
			}
			return q
		}
		text := guard(func() []byte { return []byte(x.Text(c.Base)) })
		app := testAppend(func(b []byte) []byte { return x.Append(b, c.Base) })
		decimal := hex.EncodeToString([]byte(x.String()))
		appendText := testAppend(func(b []byte) []byte {
			out, err := x.AppendText(b)
			if err != nil {
				t.Fatal(err)
			}
			return out
		})
		marshaled, err := x.MarshalText()
		if err != nil {
			t.Fatal(err)
		}
		js, err := x.MarshalJSON()
		if err != nil {
			t.Fatal(err)
		}
		signed := guard(func() []byte { return n.abs.itoa(n.neg, c.Base) })
		unsigned := guard(func() []byte { return n.abs.utoa(c.Base) })
		got := strings.Join([]string{text, app, decimal, appendText, hex.EncodeToString(marshaled), hex.EncodeToString(js), signed, unsigned}, "|")
		if got != c.Want {
			t.Fatalf("row %d %+v gave %q", row, c, got)
		}
	}
}

package big

import (
	"bytes"
	"encoding/gob"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"testing"
)

type formatState struct {
	buff                    bytes.Buffer
	flags, width, precision int
	write, one, text        int
}

func (s *formatState) Write(p []byte) (int, error) { s.write++; return s.buff.Write(p) }
func (s *formatState) Width() (int, bool)          { return s.width, s.width >= 0 }
func (s *formatState) Precision() (int, bool)      { return s.precision, s.precision >= 0 }
func (s *formatState) Flag(c int) bool {
	for i, v := range "+ #-0" {
		if c == int(v) {
			return s.flags&(1<<i) != 0
		}
	}
	return false
}

type formatByte struct{ *formatState }

func (s formatByte) WriteByte(b byte) error { s.one++; return s.buff.WriteByte(b) }

type formatText struct{ *formatState }

func (s formatText) WriteString(v string) (int, error) { s.text++; return s.buff.WriteString(v) }

type formatBoth struct{ formatByte }

func (s formatBoth) WriteString(v string) (int, error) { s.text++; return s.buff.WriteString(v) }

func TestGoLeanIntFormat(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_BIG_INT_FORMAT"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	d := gob.NewDecoder(f)
	for row := 0; ; row++ {
		var c struct {
			Value                                  string
			Nil                                    bool
			Verb                                   rune
			Flags, Width, Precision, Count, Writer int
			Raw                                    []byte
			Want                                   string
		}
		if err := d.Decode(&c); err != nil {
			if err == io.EOF && row > 0 {
				t.Logf("%d pinned Int format rows", row)
				return
			}
			t.Fatal(err)
		}
		var n *Int
		if !c.Nil {
			var ok bool
			n, ok = new(Int).SetString(c.Value, 10)
			if !ok {
				t.Fatal(c.Value)
			}
		}
		fs := &formatState{flags: c.Flags, width: c.Width, precision: c.Precision}
		n.Format(fs, c.Verb)
		w := new(formatState)
		writers := []fmt.State{w, formatByte{w}, formatText{w}, formatBoth{formatByte{w}}}
		writeMultiple(writers[c.Writer], string(c.Raw), c.Count)
		var write, one, text int
		if len(c.Raw) > 0 && c.Count > 0 {
			switch {
			case len(c.Raw) == 1 && c.Writer&1 != 0:
				one = c.Count
			case c.Writer&2 != 0:
				text = c.Count
			default:
				write = c.Count
			}
		}
		if w.write != write || w.one != one || w.text != text {
			t.Fatal("wrong writer dispatch")
		}
		got := hex.EncodeToString(fs.buff.Bytes()) + "|" + hex.EncodeToString(w.buff.Bytes())
		if got != c.Want {
			t.Fatalf("row %d %+v got %s", row, c, got)
		}
	}
}

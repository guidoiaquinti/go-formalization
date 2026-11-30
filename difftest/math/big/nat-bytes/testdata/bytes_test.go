package big

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"slices"
	"testing"
)

func TestGoLeanNatBytes(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_NAT_BYTES"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	d := gob.NewDecoder(f)
	parse := func(s string) *Int {
		x, ok := new(Int).SetString(s, 10)
		if !ok {
			t.Fatal(s)
		}
		return x
	}
	text := func(x nat) string { return (&Int{abs: x.norm()}).String() }
	code := func(b bool) int {
		if b {
			return 1
		}
		return 0
	}
	valueOf := func(bytes []byte) *Int {
		v := new(Int)
		for _, b := range bytes {
			v.Lsh(v, 8)
			v.Add(v, NewInt(int64(b)))
		}
		return v
	}
	for row := 0; ; row++ {
		var c struct {
			X, Z, Payload, Buffer, Want           string
			N, Cap, Len, Nil, InputLen, OutputLen int
		}
		if err := d.Decode(&c); err != nil {
			if err == io.EOF && row > 0 {
				t.Logf("%d pinned natural byte rows", row)
				return
			}
			t.Fatal(err)
		}
		makeBytes := func(s string, n int) []byte {
			x := parse(s)
			result := make([]byte, n)
			for j := range result {
				result[n-1-j] = byte(x.Uint64())
				x.Rsh(x, 8)
			}
			return result
		}
		x := parse(c.X).abs
		before := slices.Clone(x)
		buffer := makeBytes(c.Buffer, c.OutputLen)
		index := func() (value string) {
			defer func() {
				if p := recover(); p != nil {
					if p != "math/big: buffer too small to fit value" {
						panic(p)
					}
					value = "panic"
				}
			}()
			return fmt.Sprint(x.bytes(buffer))
		}()
		payload := makeBytes(c.Payload, c.InputLen)
		original := bytes.Clone(payload)
		var old nat
		if c.Nil == 0 {
			old = make(nat, c.Cap)
			copy(old, parse(c.Z).abs)
		}
		newStorage := old[:c.Len].setBytes(payload)
		word := bigEndianWord(makeBytes(c.Payload, max(c.InputLen, _S)))
		reused := cap(newStorage) == 0 && cap(old) == 0 || alias(newStorage, old)
		got := fmt.Sprintf("%s:%s|%d:%d:%d:%d:%s:%s|%d", index, valueOf(buffer), len(newStorage), cap(newStorage),
			code(newStorage == nil), code(reused), text(newStorage[:cap(newStorage)]), text(old), word)
		if got != c.Want || !bytes.Equal(payload, original) || !slices.Equal(x, before) {
			t.Fatalf("row %d %+v Go got %q or changed input", row, c, got)
		}
	}
}

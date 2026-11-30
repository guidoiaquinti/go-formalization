package sha256

import (
	"encoding/gob"
	"encoding/hex"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
)

type digestFixture struct {
	Op, Variant, Split int
	Data               []byte
	Want               string
}

func fields(d *Digest) string {
	s := make([]string, 0, len(d.h))
	for _, word := range d.h {
		s = append(s, strconv.FormatUint(uint64(word), 10))
	}
	return fmt.Sprintf("%s/%d/%d/%x", strings.Join(s, ","), d.nx, d.len, d.x)
}

func consumeFixture(data []byte, bits int) (row string) {
	defer func() {
		if recover() != nil {
			row = "panic"
		}
	}()
	if bits == 32 {
		tail, n := consumeUint32(data)
		return fmt.Sprintf("%d:%x", n, tail)
	}
	tail, n := consumeUint64(data)
	return fmt.Sprintf("%d:%x", n, tail)
}

func digestRow(t *testing.T, c digestFixture) string {
	t.Helper()
	d := New()
	if c.Variant == 224 {
		d = New224()
	}
	initial := fields(d)
	switch c.Op {
	case 0:
		head, err := d.Write(c.Data[:c.Split])
		if err != nil {
			t.Fatal(err)
		}
		first := fields(d)
		tail, err := d.Write(c.Data[c.Split:])
		if err != nil {
			t.Fatal(err)
		}
		state := fields(d)
		wire, err := d.MarshalBinary()
		if err != nil {
			t.Fatal(err)
		}
		appended, err := d.AppendBinary([]byte{0x4a, 0, 0x7f})
		if err != nil {
			t.Fatal(err)
		}
		summed := d.Sum([]byte{0x4a, 0, 0x7f})
		if fields(d) != state {
			t.Fatal("Sum changed its receiver")
		}
		done := *d
		raw := done.checkSum()
		copy, err := d.Clone()
		if err != nil {
			t.Fatal(err)
		}
		cloned := copy.(*Digest)
		if cloned == d || fields(cloned) != state {
			t.Fatal("Clone returned the original receiver or changed its state")
		}
		if _, err := cloned.Write([]byte{0xd3}); err != nil {
			t.Fatal(err)
		}
		if fields(d) != state {
			t.Fatal("Clone's write changed the original receiver")
		}
		size := d.Size()
		var nilDigest *Digest
		d.Reset()
		return strings.Join([]string{
			initial, strconv.Itoa(size), strconv.Itoa(nilDigest.BlockSize()), strconv.Itoa(head + tail),
			first, state, hex.EncodeToString(wire), hex.EncodeToString(appended),
			hex.EncodeToString(summed), fields(&done), hex.EncodeToString(raw[:]), fields(cloned), fields(d),
		}, "|")
	case 1:
		err := d.UnmarshalBinary(c.Data)
		if err == nil {
			wire, err := d.MarshalBinary()
			if err != nil {
				t.Fatal(err)
			}
			return fmt.Sprintf("ok|%s|%x", fields(d), wire)
		}
		switch err.Error() {
		case "crypto/sha256: invalid hash state identifier":
			return "identifier|" + fields(d)
		case "crypto/sha256: invalid hash state size":
			return "size|" + fields(d)
		default:
			t.Fatalf("unexpected UnmarshalBinary error %v", err)
		}
	case 2:
		if err := d.UnmarshalBinary(c.Data[:108]); err != nil {
			t.Fatal(err)
		}
		blockGeneric(d, c.Data[108:])
		return fields(d)
	case 3:
		return consumeFixture(c.Data, 32) + "|" + consumeFixture(c.Data, 64)
	}
	t.Fatalf("unknown case %d", c.Op)
	return ""
}

func TestGoLeanSHA256Digest(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_SHA256_DIGEST"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var cases []digestFixture
	if err := gob.NewDecoder(f).Decode(&cases); err != nil {
		t.Fatal(err)
	}
	for i, c := range cases {
		if got := digestRow(t, c); got != c.Want {
			t.Fatalf("row %d op %d SHA-%d size %d split %d: Go %q, Lean %q", i, c.Op, c.Variant, len(c.Data), c.Split, got, c.Want)
		}
	}
	t.Logf("%d SHA-2 internal observations agree", len(cases))
}

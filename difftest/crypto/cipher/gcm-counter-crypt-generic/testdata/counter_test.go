package cipher

import (
	"bytes"
	"encoding/gob"
	"os"
	"slices"
	"testing"
)

type counterSpy struct {
	Block
	calls [][16]byte
}

func (b *counterSpy) Encrypt(dst, src []byte) {
	b.calls = append(b.calls, [16]byte(src))
	copy(dst, src)
}

func invokeCounter(b Block, out, src []byte, counter *[16]byte) (raised any) {
	defer func() { raised = recover() }()
	gcmCounterCryptGeneric(b, out, src, counter)
	return nil
}

func TestGoLeanGCMCounter(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_GCM_COUNTER"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows []struct {
		Counter, Final [16]byte
		Src, Out       []byte
		Short          bool
		Calls          [][16]byte
	}
	if err := gob.NewDecoder(f).Decode(&rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 51048 {
		t.Fatalf("unexpected case count: %d", len(rows))
	}
	for i, row := range rows {
		out := bytes.Repeat([]byte{0xa5}, len(row.Out))
		src := bytes.Clone(row.Src)
		counter := row.Counter
		var b counterSpy
		raised := invokeCounter(&b, out, src, &counter)
		var wantPanic any
		if row.Short {
			wantPanic = "subtle.XORBytes: dst too short"
		}
		if raised != wantPanic || !bytes.Equal(out, row.Out) || !bytes.Equal(src, row.Src) ||
			counter != row.Final || !slices.Equal(b.calls, row.Calls) {
			t.Fatalf("row %d: got output %x, counter %x, calls %x, panic %v", i, out, counter, b.calls, raised)
		}
	}
}

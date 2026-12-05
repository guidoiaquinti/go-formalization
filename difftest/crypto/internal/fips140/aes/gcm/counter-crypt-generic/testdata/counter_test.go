package gcm

import (
	"bytes"
	"crypto/internal/fips140/aes"
	"encoding/gob"
	"os"
	"testing"
)

func invokeCounter(b *aes.Block, out, src []byte, counter *[16]byte) (raised any) {
	defer func() { raised = recover() }()
	gcmCounterCryptGeneric(b, out, src, counter)
	return nil
}

func TestGoLeanFIPSGCMCounter(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_FIPS_GCM_COUNTER"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows []struct {
		Counter, Final [16]byte
		Src, Out       []byte
		Short          bool
	}
	if err := gob.NewDecoder(f).Decode(&rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 51048 {
		t.Fatalf("unexpected case count: %d", len(rows))
	}
	block, err := aes.New(make([]byte, 16))
	if err != nil {
		t.Fatal(err)
	}
	for i, row := range rows {
		out := bytes.Repeat([]byte{0xa5}, len(row.Out))
		src := bytes.Clone(row.Src)
		counter := row.Counter
		raised := invokeCounter(block, out, src, &counter)
		var wantPanic any
		if row.Short {
			wantPanic = "subtle.XORBytes: dst too short"
		}
		if raised != wantPanic || !bytes.Equal(out, row.Out) || !bytes.Equal(src, row.Src) ||
			counter != row.Final {
			t.Fatalf("row %d: got output %x, counter %x, panic %v", i, out, counter, raised)
		}
	}
}

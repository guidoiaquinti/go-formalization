package subtle

import (
	"bytes"
	"encoding/gob"
	"io"
	"os"
	"testing"
)

type xorKernelFixture struct {
	Memory           []byte
	Dst, A, B, Count int
	Want             []byte
}

func TestGoLeanXorKernel(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_CRYPTO_XOR_KERNEL"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	decoder := gob.NewDecoder(file)
	for i := 0; ; i++ {
		var c xorKernelFixture
		if err := decoder.Decode(&c); err != nil {
			if err == io.EOF {
				t.Logf("%d direct kernel observations", i)
				return
			}
			t.Fatal(err)
		}
		xorBytes(&c.Memory[c.Dst], &c.Memory[c.A], &c.Memory[c.B], c.Count)
		if !bytes.Equal(c.Memory, c.Want) {
			t.Fatalf("case %d count %d: memory got %x, want %x", i, c.Count, c.Memory, c.Want)
		}
	}
}

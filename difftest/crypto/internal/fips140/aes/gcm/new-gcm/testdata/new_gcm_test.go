package gcm

import (
	"bufio"
	"crypto/internal/fips140/aes"
	"fmt"
	"io"
	"os"
	"runtime"
	"testing"
)

func invokeNewGCM(construct func(*aes.Block, int, int) (*GCM, error), block *aes.Block, nonce, tag int) (out *GCM, err error, raised any) {
	defer func() { raised = recover() }()
	out, err = construct(block, nonce, tag)
	return out, err, nil
}

func TestGoLeanFIPSAESNewGCM(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_FIPS_AES_NEW_GCM"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	reader := bufio.NewReader(f)
	for row := 0; ; row++ {
		var present, keySize, nonce, tag int
		count, err := fmt.Fscan(reader, &present, &keySize, &nonce, &tag)
		if count == 0 && err == io.EOF {
			if row != 51432 {
				t.Fatalf("read %d cases, want 51432", row)
			}
			break
		}
		if err != nil {
			t.Fatalf("row %d: %v", row, err)
		}
		var block *aes.Block
		var copyOfBlock aes.Block
		if keySize != 0 {
			block, err = aes.New(make([]byte, keySize))
			if err != nil {
				t.Fatal(err)
			}
			copyOfBlock = *block
		}
		state := GCM{nonceSize: 91, tagSize: 92}
		initial := state
		var destination *GCM
		if present == 1 {
			destination = &state
		}
		direct := func(b *aes.Block, n, t int) (*GCM, error) {
			return newGCM(destination, b, n, t)
		}
		out := checkConstructor(t, row, direct, destination == nil, block, nonce, tag)
		if out != nil && out != destination {
			t.Fatalf("row %d: internal constructor returned a different destination", row)
		}
		if out == nil && state != initial {
			t.Fatalf("row %d: failed internal constructor changed destination", row)
		}
		first := checkConstructor(t, row, New, false, block, nonce, tag)
		if first == nil {
			continue
		}
		second := checkConstructor(t, row, New, false, block, nonce, tag)
		if first == second {
			t.Fatalf("row %d: exported constructor reused its destination", row)
		}
		*block = aes.Block{}
		for _, created := range []*GCM{out, first, second} {
			if created != nil && created.cipher != copyOfBlock {
				t.Fatalf("row %d: constructed state lost its copied block", row)
			}
		}
		first.nonceSize = 0
		if second.nonceSize != nonce {
			t.Fatalf("row %d: repeated calls share nonce size storage", row)
		}
	}
}

func checkConstructor(t *testing.T, row int, construct func(*aes.Block, int, int) (*GCM, error),
	nilDestination bool, block *aes.Block, nonce, tag int) *GCM {
	t.Helper()
	var initial aes.Block
	if block != nil {
		initial = *block
	}
	out, err, raised := invokeNewGCM(construct, block, nonce, tag)
	if block != nil && *block != initial {
		t.Fatalf("row %d: constructor modified its input block", row)
	}
	var wantError string
	switch {
	case tag < 12 || tag > 16:
		wantError = "cipher: incorrect tag size given to GCM"
	case nonce <= 0:
		wantError = "cipher: the nonce can't have zero length"
	case nilDestination || block == nil:
		if _, ok := raised.(runtime.Error); !ok {
			t.Fatalf("row %d: expected nil dereference, got %v", row, raised)
		}
		return nil
	default:
		if out == nil || err != nil || raised != nil {
			t.Fatalf("row %d: expected initialized state, got %p, error %v and panic %v", row, out, err, raised)
		}
		if out.cipher != initial || out.nonceSize != nonce || out.tagSize != tag {
			t.Fatalf("row %d: wrong copied block or sizes", row)
		}
		return out
	}
	if out != nil || raised != nil || err == nil || err.Error() != wantError {
		t.Fatalf("row %d: got output %p, error %v and panic %v, want %q", row, out, err, raised, wantError)
	}
	return nil
}

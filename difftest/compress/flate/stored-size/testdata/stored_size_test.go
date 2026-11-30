package flate

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"testing"
)

func TestGoLeanStoredSize(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_FLATE_STORED_SIZE_ROWS"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()

	rows := bufio.NewReader(file)
	payload := make([]byte, (1<<20)+1)
	receivers := []*huffmanBitWriter{nil, {}}
	for {
		var length, wantBits int
		var wantFits bool
		n, err := fmt.Fscan(rows, &length, &wantBits, &wantFits)
		if n == 0 && err == io.EOF {
			return
		}
		if err != nil {
			t.Fatal(err)
		}

		var input []byte
		if length >= 0 {
			input = payload[:length]
		}
		for _, writer := range receivers {
			bits, fits := writer.storedSize(input)
			if bits != wantBits || fits != wantFits {
				t.Fatalf("length %d, nil receiver %t: got (%d, %t), want (%d, %t)",
					length, writer == nil, bits, fits, wantBits, wantFits)
			}
		}
	}
}

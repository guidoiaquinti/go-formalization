package subtle

import (
	"encoding/gob"
	"io"
	"os"
	"testing"
)

type byteOrderFixture struct {
	X, Y []byte
	Want int
}

func TestGoLeanLessOrEqBytes(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_CRYPTO_LESS_OR_EQ_BYTES"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	decoder := gob.NewDecoder(file)
	for {
		var c byteOrderFixture
		if err := decoder.Decode(&c); err != nil {
			if err == io.EOF {
				return
			}
			t.Fatal(err)
		}
		if got := ConstantTimeLessOrEqBytes(c.X, c.Y); got != c.Want {
			t.Fatalf("case %x <= %x: Go got %d, want %d", c.X, c.Y, got, c.Want)
		}
	}
}

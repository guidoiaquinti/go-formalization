package gcm

import (
	"encoding/gob"
	"os"
	"testing"
)

func TestGoLeanCMACShiftLeft(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_CMAC_SHIFT_LEFT"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows []struct {
		Block, Shifted [16]byte
		Carry          byte
	}
	if err := gob.NewDecoder(f).Decode(&rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 55097 {
		t.Fatalf("read %d cases, want 55097", len(rows))
	}
	for i, row := range rows {
		block := row.Block
		carry := shiftLeft(&block)
		if carry != row.Carry || block != row.Shifted {
			t.Fatalf("row %d, input %x: got (%d, %x), want (%d, %x)",
				i, row.Block, carry, block, row.Carry, row.Shifted)
		}
	}
}

package bzip2

import (
	"encoding/json"
	"os"
	"testing"
)

func TestGoLeanCRC(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_BZIP2_CRC_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	var evidence struct {
		Table [256]uint32
		Cases []struct {
			Initial uint32
			Data    []byte
			Want    uint32
		}
	}
	if err := json.NewDecoder(file).Decode(&evidence); err != nil {
		t.Fatal(err)
	}
	for i, want := range evidence.Table {
		if crctab[i] != want {
			t.Fatalf("table entry %d: got %08x, want %08x", i, crctab[i], want)
		}
	}
	for i, tc := range evidence.Cases {
		if got := updateCRC(tc.Initial, tc.Data); got != tc.Want {
			t.Fatalf("case %d: crc=%08x, want %08x", i, got, tc.Want)
		}
		split := len(tc.Data) / 2
		first := updateCRC(tc.Initial, tc.Data[:split])
		if got := updateCRC(first, tc.Data[split:]); got != tc.Want {
			t.Fatalf("case %d split: crc=%08x, want %08x", i, got, tc.Want)
		}
	}
}

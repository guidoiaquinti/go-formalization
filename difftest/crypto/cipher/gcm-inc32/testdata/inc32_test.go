package cipher

import (
	"os"
	"testing"
)

func TestGoLeanGCMInc32(t *testing.T) {
	input, err := os.ReadFile(os.Getenv("GOLEAN_GCM_INC32"))
	if err != nil {
		t.Fatal(err)
	}
	if len(input) != 51000*16 {
		t.Fatalf("unexpected fixture size %d", len(input))
	}
	for i := 0; i < len(input); i += 16 {
		block := [16]byte(input[i : i+16])
		want := block
		for j := 15; j >= 12; j-- {
			want[j]++
			if want[j] != 0 {
				break
			}
		}
		gcmInc32(&block)
		if block != want {
			t.Fatalf("row %d, input %x: got %x, want %x", i/16, input[i:i+16], block, want)
		}
	}
}

package saferio

import (
	"bufio"
	"fmt"
	"os"
	"testing"
)

func TestGoLeanSliceCap(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_SAFERIO_SLICE_CAP_INPUT"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		var generic bool
		var size, count uint64
		var want int
		if _, err := fmt.Sscan(scanner.Text(), &generic, &size, &count, &want); err != nil {
			t.Fatal(err)
		}
		var got int
		if generic {
			switch size {
			case 0:
				got = SliceCap[struct{}](count)
			case 1:
				got = SliceCap[byte](count)
			case 3:
				got = SliceCap[[3]byte](count)
			case 8:
				got = SliceCap[uint64](count)
			case 10<<20 + 1:
				got = SliceCap[[10<<20 + 1]byte](count)
			default:
				t.Fatalf("no generic probe for size %d", size)
			}
			if explicit := SliceCapWithSize(size, count); got != explicit {
				t.Fatalf("generic and explicit size %d give %d and %d for count %d", size, got, explicit, count)
			}
		} else {
			got = SliceCapWithSize(size, count)
		}
		if got != want {
			t.Fatalf("generic=%t size=%d count=%d: got %d, want %d", generic, size, count, got, want)
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
}

package image

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"testing"
)

func TestGoLeanYCbCrSize(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_IMAGE_YCBCR_SIZE_INPUT"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	input := bufio.NewReader(file)
	for cases := 0; ; cases++ {
		var ratio int
		var r Rectangle
		var want [4]int
		n, err := fmt.Fscan(input, &ratio, &r.Min.X, &r.Min.Y, &r.Max.X, &r.Max.Y,
			&want[0], &want[1], &want[2], &want[3])
		if n == 0 && err == io.EOF {
			if cases != 50750 {
				t.Fatalf("read %d size cases, want 50750", cases)
			}
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		w, h, cw, ch := yCbCrSize(r, YCbCrSubsampleRatio(ratio))
		if got := [4]int{w, h, cw, ch}; got != want {
			t.Fatalf("case %d: size(%v, %d)=%v, want %v", cases, r, ratio, got, want)
		}
	}
}

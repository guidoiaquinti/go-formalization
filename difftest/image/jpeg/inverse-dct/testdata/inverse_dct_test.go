package jpeg

import (
	"bufio"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanJPEGInverseDCT(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_JPEG_INVERSE_DCT_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for i := 1; scanner.Scan(); i++ {
		fields := strings.Fields(scanner.Text())
		if len(fields) != 131 || fields[0] != fields[66] {
			t.Fatalf("case %d: unexpected input or output fields", i)
		}
		var b block
		for j := range b {
			word, err := strconv.ParseInt(fields[j+2], 10, 32)
			if err != nil {
				t.Fatal(err)
			}
			b[j] = int32(word)
		}
		switch fields[1] {
		case "0":
			idctCols(&b)
		case "1":
			idctRows(&b)
		case "2":
			idct(&b)
		default:
			t.Fatalf("case %d: unknown transform", i)
		}
		for j, x := range b {
			if got, want := strconv.FormatInt(int64(x), 10), fields[j+67]; got != want {
				t.Fatalf("case %d coefficient %d: Go %s, Lean %s, input %v", i, j, got, want, fields[:66])
			}
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
}

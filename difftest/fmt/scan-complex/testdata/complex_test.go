package fmt_test

import (
	"bufio"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanFmtScanComplex(t *testing.T) {
	file, err := os.OpenFile(os.Getenv("GOLEAN_FMT_SCAN_COMPLEX_ROWS"), os.O_WRONLY|os.O_TRUNC, 0600)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	out := bufio.NewWriter(file)
	write := func(size, limit int, verb rune, text string) {
		t.Helper()
		var row strings.Builder
		fmt.Fprintf(&row, "%d %d %d %d %d", strconv.IntSize, size, limit, verb, len(text))
		writeBytes := func(text string) {
			for _, b := range []byte(text) {
				fmt.Fprintf(&row, " %d", b)
			}
		}
		writeBytes(text)
		realText, imagText := fmt.GoLeanFmtComplexInputs(text, limit)
		for _, component := range []string{realText, imagText} {
			prefix, _, _ := strings.Cut(component, "p")
			for _, candidate := range []string{component, prefix} {
				f, err := strconv.ParseFloat(candidate, size/2)
				status := 0
				if err != nil {
					switch err.(*strconv.NumError).Err {
					case strconv.ErrSyntax:
						status = 1
					case strconv.ErrRange:
						status = 2
					default:
						t.Fatal(err)
					}
				}
				fmt.Fprintf(&row, " %d %d %d", len(candidate), math.Float64bits(f), status)
				writeBytes(candidate)
			}
		}
		result := fmt.GoLeanFmtScanComplex(text, limit, verb, size)
		if limit == 30 && verb == 'v' && text == "1-0i" {
			want := fmt.Sprintf("%d,%d", math.Float64bits(1), uint64(1)<<63)
			if result != want {
				t.Fatalf("signed zero: got %s, expected %s", result, want)
			}
		}
		if _, err := fmt.Fprintf(out, "%s|%s\n", row.String(), result); err != nil {
			t.Fatal(err)
		}
	}
	inputs := []string{"", " ", "?", "1+2i", "(1-2i)", "(1+2i", "1 +2i", "1-0i",
		"0x1p2+0x2p1i", "1p2-2p3i", "NaN+Infi", "+i", "1++2i", "1+2I", "1e90+1e9999i", "\xff"}
	verbs := []rune("beEfFgGvq")
	for _, size := range []int{64, 128} {
		for _, limit := range []int{0, 1, 4, 30} {
			for _, verb := range verbs {
				for _, input := range inputs {
					write(size, limit, verb, input)
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			text := inputs[random.IntN(len(inputs))]
			if random.IntN(2) == 0 {
				text = fmt.Sprintf("%d%+di", int32(random.Uint32()), int32(random.Uint32()))
				if random.IntN(2) == 0 {
					text = "(" + text + ")"
				}
			}
			write(64+64*random.IntN(2), random.IntN(31), verbs[random.IntN(len(verbs))], text)
		}
	}
	if err := out.Flush(); err != nil {
		t.Fatal(err)
	}
}

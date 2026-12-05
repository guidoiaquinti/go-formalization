package main

import (
	"fmt"
	"log"
	"os"
	"strings"
	"unicode"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type interval struct{ low, high rune }

func checkUpperRanges() error {
	const model = "lean/GoLean/Go/Types/ObjectUpperData.lean"
	data, err := os.ReadFile(model)
	if err != nil {
		return err
	}
	_, tail, ok := strings.Cut(string(data), "def upperRanges : Array (Nat × Nat) := #[\n")
	if !ok {
		return fmt.Errorf("missing uppercase table in %s", model)
	}
	body, _, ok := strings.Cut(tail, "\n]")
	if !ok {
		return fmt.Errorf("unterminated uppercase table in %s", model)
	}
	var ranges []interval
	for line := range strings.SplitSeq(body, "\n") {
		var span interval
		count, _ := fmt.Sscanf(strings.TrimSpace(line), "(%d, %d),", &span.low, &span.high)
		if count != 2 || strings.TrimSpace(line) != fmt.Sprintf("(%d, %d),", span.low, span.high) ||
			span.low < 0 || span.high > unicode.MaxRune || span.low > span.high {
			return fmt.Errorf("invalid uppercase range %q", line)
		}
		if len(ranges) != 0 && ranges[len(ranges)-1].high >= span.low {
			return fmt.Errorf("overlapping or unsorted range %q", line)
		}
		ranges = append(ranges, span)
	}
	members, j := 0, 0
	for r := rune(0); r <= unicode.MaxRune; r++ {
		for j < len(ranges) && ranges[j].high < r {
			j++
		}
		got := j < len(ranges) && ranges[j].low <= r
		if want := unicode.Is(unicode.Lu, r); got != want {
			return fmt.Errorf("uppercase table mismatch at U+%04X: got %t, want %t", r, got, want)
		}
		if got {
			members++
		}
	}
	fmt.Printf("%d uppercase intervals and %d members agree with Go Unicode %s over all %d code points\n",
		len(ranges), members, unicode.Version, unicode.MaxRune+1)
	return nil
}

func main() {
	const fixture = "difftest/encoding/gob/is-exported/review/testdata/classification_test.go"
	if err := check.TestInPackage("encoding/gob", "TestGoLeanIsExportedReview", fixture); err != nil {
		log.Fatal(err)
	}
	if err := checkUpperRanges(); err != nil {
		log.Fatal(err)
	}
}

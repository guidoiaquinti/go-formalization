package fmt_test

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanFmtScannerRead(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_FMT_SCANNER_READ_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	for i := 1; scanner.Scan(); i++ {
		input, output, found := strings.Cut(scanner.Text(), "|")
		if !found {
			t.Fatalf("case %d: missing Lean output", i)
		}
		var maximum, length int
		if _, err := fmt.Sscan(input, &maximum, &length); err != nil {
			t.Fatal(err)
		}
		fields := strings.Fields(input)[2:]
		data := make([]byte, len(fields))
		for j, field := range fields {
			value, err := strconv.ParseUint(field, 10, 8)
			if err != nil {
				t.Fatal(err)
			}
			data[j] = byte(value)
		}
		src, dst := string(data[:length]), data[length:]
		original := string(dst)
		const message = "ScanState's Read should not be called. Use ReadRune"
		n, readErr := fmt.GoLeanFmtScanStateRead(dst)
		if n != 0 || readErr == nil || readErr.Error() != message || string(dst) != original {
			t.Fatalf("case %d: Read changed destination or returned (%d, %v)", i, n, readErr)
		}
		w, set, n, readErr, count, sourceErr, remaining, unchanged := fmt.GoLeanFmtScannerRead(maximum, src, dst)
		if !unchanged || (sourceErr != nil && sourceErr != io.EOF) {
			t.Fatalf("case %d: unexpected Read mutation or source error %v", i, sourceErr)
		}
		expectedWidth, expectedSet := maximum, maximum != 1<<30
		if !expectedSet {
			expectedWidth = 0
		}
		m := min(len(src), len(original))
		want := fmt.Sprintf("%d|%t|0|%s|%x|%d|%t|%x|%x", expectedWidth, expectedSet,
			message, original, m, m == 0, src[:m]+original[m:], src[m:])
		got := fmt.Sprintf("%d|%t|%d|%v|%x|%d|%t|%x|%x", w, set, n, readErr,
			original, count, sourceErr == io.EOF, dst, remaining)
		if got != want || output != want {
			t.Fatalf("case %d (%s): Go %s, Lean %s, expected %s", i, input, got, output, want)
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
}

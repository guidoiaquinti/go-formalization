package comment

import (
	"bufio"
	"os"
	"strconv"
	"testing"
)

func TestGoLeanPrinterHeadingLevel(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_DOC_COMMENT_HEADING_LEVELS"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		level, err := strconv.Atoi(scanner.Text())
		if err != nil {
			t.Fatal(err)
		}
		printer := Printer{HeadingLevel: level}
		want := 3
		if level > 0 {
			want = level
		}
		if got := printer.headingLevel(); got != want {
			t.Fatalf("heading level %d: Go returned %d, want %d", level, got, want)
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
}

package comment

import (
	"bufio"
	"encoding/hex"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanPrinterHeadingID(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_DOC_COMMENT_HEADING_ID"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for index := 0; scanner.Scan(); index++ {
		fields := strings.Split(scanner.Text(), "\t")
		if len(fields) != 4 {
			t.Fatalf("case %d: invalid row %q", index, scanner.Text())
		}
		mode, err := strconv.Atoi(fields[0])
		if err != nil {
			t.Fatal(err)
		}
		text, err := hex.DecodeString(fields[2])
		if err != nil {
			t.Fatal(err)
		}
		callbackResult, err := hex.DecodeString(fields[3])
		if err != nil {
			t.Fatal(err)
		}

		var heading *Heading
		if fields[1] == "1" {
			heading = &Heading{Text: []Text{Plain(text)}}
		}
		var printer *Printer
		if mode != 0 {
			printer = &Printer{}
		}
		var calls int
		sentinel := new(int)
		if mode >= 2 {
			printer.HeadingID = func(got *Heading) string {
				calls++
				if got != heading {
					t.Fatalf("case %d: callback got heading %p, want original pointer %p", index, got, heading)
				}
				printer.HeadingID = nil
				if mode == 3 {
					panic(sentinel)
				}
				return string(callbackResult)
			}
		}
		var got string
		var failure any
		func() {
			defer func() { failure = recover() }()
			got = printer.headingID(heading)
		}()

		var want string
		var wantCalls int
		wantPanic := mode == 0 || mode == 1 && heading == nil || mode == 3
		switch mode {
		case 1:
			if heading != nil {
				want = heading.DefaultID()
			}
		case 2:
			want = string(callbackResult)
			wantCalls = 1
		case 3:
			wantCalls = 1
		}
		if calls != wantCalls || (failure != nil) != wantPanic || got != want || mode == 3 && failure != sentinel {
			t.Fatalf("case %d: mode=%d, heading=%p: got %q with %d calls and panic %v, want %q with %d calls and panic=%t",
				index, mode, heading, got, calls, failure, want, wantCalls, wantPanic)
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
}

package fmt_test

import (
	"bufio"
	"encoding/hex"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
)

func specBoolDispatch(value bool, width int, verb rune, flags, mode int) string {
	text := strconv.FormatBool(value)
	padding := width - len(text)
	if flags&1 != 0 && padding > 0 {
		switch {
		case flags&4 != 0:
			text += strings.Repeat(" ", padding)
		case flags&8 != 0:
			text = strings.Repeat("0", padding) + text
		default:
			text = strings.Repeat(" ", padding) + text
		}
	}
	if verb == 'v' || verb == 't' {
		return ":" + text
	}
	diagnostic := "bool=" + text
	if mode == 2 {
		diagnostic = "<nil>"
	}
	return ":%!" + string(verb) + "(" + diagnostic + ")"
}

func TestGoLeanFmtBoolDispatch(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_FMT_BOOL_DISPATCH_CASES"))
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
		var value, width, prec, flags, mode int
		var verb rune
		if _, err := fmt.Sscan(input, &value, &width, &prec, &verb, &flags, &mode); err != nil {
			t.Fatal(err)
		}
		want := specBoolDispatch(value != 0, width, verb, flags, mode)
		got := fmt.GoLeanFmtBoolDispatch(value != 0, width, prec, verb, flags, mode)
		if got != want || output != hex.EncodeToString([]byte(want)) {
			t.Fatalf("case %d (%s): Go %q, Lean %s, expected %q", i, input, got, output, want)
		}
		if verb == 'v' || verb == 't' {
			if other := fmt.GoLeanFmtBoolDispatch(value != 0, width, prec, 'v'+'t'-verb, flags, mode); other != got {
				t.Fatalf("case %d (%s): %%t and %%v differ", i, input)
			}
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
}

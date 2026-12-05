package fmt_test

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"testing"
)

func specHandleMethods(kind int, verb rune, flags int) (bool, string) {
	erroring, wrap, sharp := flags&1 != 0, flags&2 != 0, flags&4 != 0
	if erroring {
		return false, ":"
	}
	if verb == 'w' {
		if !wrap || kind < 2 || kind > 4 {
			name := []string{"int", "fmt.goleanString", "fmt.goleanError", "fmt.goleanGoString", "fmt.goleanAllMethods", "fmt.goleanFormatter"}[kind]
			return true, ":%!w(" + name + "=1)"
		}
		verb = 'v'
	}
	if kind == 4 || kind == 5 {
		return true, ":fmt:" + string(verb)
	}
	if sharp {
		if kind == 3 {
			return true, ":gos"
		}
		return false, ":"
	}
	if kind > 0 && strings.ContainsRune("vsxXq", verb) {
		text := "str"
		if kind == 2 || kind == 3 {
			text = "err"
		}
		return true, ":" + fmt.Sprintf("%"+string(verb), text)
	}
	return false, ":"
}

func TestGoLeanFmtHandleMethods(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_FMT_HANDLE_METHODS_CASES"))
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
		var kind, flags int
		var verb rune
		if _, err := fmt.Sscan(input, &kind, &verb, &flags); err != nil {
			t.Fatal(err)
		}
		handled, text := specHandleMethods(kind, verb, flags)
		want := fmt.Sprintf("%t,%x", handled, text)
		gotHandled, gotText := fmt.GoLeanFmtHandleMethods(kind, verb, flags)
		if got := fmt.Sprintf("%t,%x", gotHandled, gotText); got != want || output != want {
			t.Fatalf("case %d (%s): Go %s, Lean %s, expected %s", i, input, got, output, want)
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
}

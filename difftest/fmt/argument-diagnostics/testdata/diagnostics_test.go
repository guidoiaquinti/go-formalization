package fmt_test

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanFmtArgumentDiagnostics(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_FMT_ARGUMENT_DIAGNOSTICS_CASES"))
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
		fields := strings.Fields(input)
		word, err := strconv.ParseInt(fields[0], 10, 32)
		if err != nil {
			t.Fatal(err)
		}
		prefix := make([]byte, len(fields)-1)
		for j := range prefix {
			b, err := strconv.ParseUint(fields[j+1], 10, 8)
			if err != nil {
				t.Fatal(err)
			}
			prefix[j] = byte(b)
		}
		verb := rune(word)
		start := string(prefix) + "%!" + string(verb)
		want := []string{fmt.Sprintf("%x", start+"(BADINDEX)"), fmt.Sprintf("%x", start+"(MISSING)")}
		bad, missing := fmt.GoLeanFmtArgumentDiagnostics(prefix, verb)
		got := []string{fmt.Sprintf("%x", bad), fmt.Sprintf("%x", missing)}
		bound := (int(verb)%33 + 33) % 33
		for _, suffix := range []string{"<nil>", "?int?", "?*int?", "?interface {}?",
			"?map[string]int?", fmt.Sprintf("?[%d]uint8?", bound)} {
			want = append(want, fmt.Sprintf("%x", string(prefix)+suffix))
		}
		for _, text := range fmt.GoLeanFmtUnknownTypes(prefix, bound) {
			got = append(got, fmt.Sprintf("%x", text))
		}
		for _, suffix := range []string{"(<nil>)", "(int=42)", "(bool=true)", "(fmt.goLeanDiagnosticString=raw)"} {
			want = append(want, fmt.Sprintf("%x,false", start+suffix))
		}
		diagnostics, erroring := fmt.GoLeanFmtBadVerb(prefix, verb)
		for j, text := range diagnostics {
			got = append(got, fmt.Sprintf("%x,%t", text, erroring[j]))
		}
		method := "String"
		if verb%2 != 0 {
			method = "Format"
		}
		want = append(want,
			fmt.Sprintf("%x,false,false,11,7", prefix),
			fmt.Sprintf("%x,false,false,0,0", start+"(PANIC="+method+" method: boom)"),
			fmt.Sprintf("%x,false,true,11,7", string(prefix)+"<nil>"),
			fmt.Sprintf("%x,true,true,11,7", prefix),
		)
		got = append(got, fmt.GoLeanFmtCatchPanic(prefix, verb, method)...)
		if g, expected := strings.Join(got, "|"), strings.Join(want, "|"); g != expected || output != expected {
			t.Fatalf("case %d (%s): Go %s, Lean %s, expected %s", i, input, g, output, expected)
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
}

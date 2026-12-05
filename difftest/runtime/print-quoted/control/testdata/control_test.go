package runtime_test

import (
	"runtime"
	"strings"
	"testing"
)

func TestGoLeanPrintQuotedControl(t *testing.T) {
	fixtures := []struct{ input, want string }{
		{"", `""`},
		{"a\x01z", `"a\x01z"`},
		{"a\x02z", `"a\x02z"`},
		{"\n\r\t\"\\x", `"\n\r\t\"\\x"`},
		{"\nA", `"\nA"`},
		{"\xef\xbf\xbd\xff", `"\ufffd\xff"`},
		{"\x7fß🙂", `"\u007f\u00df\U0001f642"`},
		{"\xc3\xa9\xe2\x82Z", `"\u00e9\xe2\x82Z"`},
	}
	for _, control := range []struct {
		name   string
		mutate func(string) string
		want   int
	}{
		{"pinned helper", func(s string) string { return s }, 0},
		{"wrong control byte", strings.NewReplacer(`\x01`, `\x02`).Replace, 1},
		{"confuse malformed byte with replacement rune", strings.NewReplacer(`\xff`, `\ufffd`).Replace, 1},
		{"misclassify ASCII DEL", strings.NewReplacer(`\u007f`, `\x7f`).Replace, 1},
		{"short supplementary width", strings.NewReplacer(`\U0001f642`, `\u1f642`).Replace, 1},
		{"hex escape a lone newline", strings.NewReplacer(`\nA`, `\x0aA`).Replace, 1},
	} {
		t.Run(control.name, func(t *testing.T) {
			mismatches := 0
			for _, fixture := range fixtures {
				got := control.mutate(runtime.CaptureGoLeanPrintQuoted(fixture.input))
				if got != fixture.want {
					mismatches++
				}
			}
			if mismatches != control.want {
				t.Fatalf("mismatches = %d, want %d", mismatches, control.want)
			}
		})
	}
}

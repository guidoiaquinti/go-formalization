package comment

import (
	"bytes"
	"testing"
)

func TestGoLeanEscapeReview(t *testing.T) {
	var md *mdPrinter
	var html *htmlPrinter
	for _, test := range []struct {
		name   string
		escape func(*bytes.Buffer, string)
		input  string
		want   string
	}{
		{"markdown", md.escape, "Résumé [a]*_\x60\\<\nfin\r\n", "Résumé \\[a]\\*\\_\\\x60\\\\\\< fin\r "},
		{"html", html.escape, "Résumé 'A' & \"B\" < C > D\n", "Résumé &apos;A&apos; &amp; &quot;B&quot; &lt; C &gt; D\n"},
	} {
		t.Run(test.name, func(t *testing.T) {
			buf := bytes.NewBufferString("prefix:")
			test.escape(buf, test.input)
			if got := buf.String(); got != "prefix:"+test.want {
				t.Fatalf("escape(%q) = %q, want %q", test.input, got, "prefix:"+test.want)
			}
			buf.ReadByte()
			test.escape(buf, "")
			if err := buf.UnreadByte(); err == nil {
				t.Fatal("empty escape preserved UnreadByte eligibility")
			}
		})
	}
}

package comment

import (
	"bytes"
	"slices"
	"testing"
)

func TestGoLeanIndentReview(t *testing.T) {
	original := []string{"", "\ta", "\t\u00a0", "\tb", "\n"}
	got := unindent(original)
	if !slices.Equal(got, []string{"a", "", "b"}) {
		t.Fatalf("unindent returned %#v", got)
	}
	got[0] = "changed"
	if original[1] != "\ta" || unindent([]string{"", "\n"}) != nil {
		t.Fatal("unindent reused input storage or changed the all-blank nil result")
	}
	if got := unindent([]string{"  ", "\u00a0"}); got == nil || len(got) != 0 {
		t.Fatalf("whitespace collapsed after allocation = %#v, want nonnil empty slice", got)
	}
	if got := unindent([]string{"\ta", " b"}); !slices.Equal(got, []string{"\ta", " b"}) {
		t.Fatalf("different tab and space prefixes were merged: %#v", got)
	}

	var printer *commentPrinter
	out := bytes.NewBufferString("prefix:")
	printer.indent(out, ">", "a\n\nb\n")
	if got := out.String(); got != "prefix:a\n>\n>b\n>" {
		t.Fatalf("indent output %q", got)
	}
	printer.indent(nil, ">", "")

	for _, text := range []string{"", "\n"} {
		out := bytes.NewBufferString("ab")
		if _, err := out.ReadByte(); err != nil {
			t.Fatal(err)
		}
		printer.indent(out, ">", text)
		if got := out.UnreadByte(); (got == nil) != (text == "") {
			t.Fatalf("indent(%q) left unexpected unread status: %v", text, got)
		}
	}
}

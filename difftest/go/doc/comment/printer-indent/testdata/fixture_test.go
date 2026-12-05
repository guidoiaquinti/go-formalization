package comment

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"
)

type indentFixture struct {
	Receiver, Buffer, CanUnread bool
	Content, Padding, Text      []byte
}

func observeIndent(t *testing.T, f indentFixture) (got string) {
	t.Helper()
	var printer *commentPrinter
	if f.Receiver {
		printer = new(commentPrinter)
	}
	var out *bytes.Buffer
	if f.Buffer {
		out = new(bytes.Buffer)
		if f.CanUnread {
			out.WriteByte('!')
		}
		out.Write(f.Content)
		if f.CanUnread {
			if _, err := out.ReadByte(); err != nil {
				t.Fatal(err)
			}
		}
	}
	defer func() {
		if recover() != nil {
			got = "panic"
		}
	}()
	printer.indent(out, string(f.Padding), string(f.Text))
	if out == nil {
		return "nil"
	}
	content := bytes.Clone(out.Bytes())
	unread := 0
	if out.UnreadByte() == nil {
		unread = 1
	}
	var row strings.Builder
	fmt.Fprintf(&row, "buffer %d", unread)
	for _, b := range content {
		fmt.Fprintf(&row, " %d", b)
	}
	return row.String()
}

func TestGoLeanIndent(t *testing.T) {
	data, err := os.ReadFile(os.Getenv("GOLEAN_DOC_INDENT_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Input indentFixture
		Want  string
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	for i, c := range cases {
		if got := observeIndent(t, c.Input); got != c.Want {
			t.Fatalf("case %d, input %+v: Go = %q, want %q", i, c.Input, got, c.Want)
		}
	}
}

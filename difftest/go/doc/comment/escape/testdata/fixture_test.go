package comment

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"
)

type escapeFixture struct {
	Markdown, Receiver, Buffer, CanUnread bool
	Content, Text                         []byte
}

func observeEscape(t *testing.T, f escapeFixture) (got string) {
	t.Helper()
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
	if f.Markdown {
		var p *mdPrinter
		if f.Receiver {
			p = new(mdPrinter)
		}
		p.escape(out, string(f.Text))
	} else {
		var p *htmlPrinter
		if f.Receiver {
			p = new(htmlPrinter)
		}
		p.escape(out, string(f.Text))
	}
	if out == nil {
		return "nil"
	}
	content := bytes.Clone(out.Bytes())
	unread := 0
	if out.UnreadByte() == nil {
		unread = 1
	}
	var row strings.Builder
	fmt.Fprintf(&row, "ok %d", unread)
	for _, b := range content {
		fmt.Fprintf(&row, " %d", b)
	}
	return row.String()
}

func TestGoLeanEscape(t *testing.T) {
	data, err := os.ReadFile(os.Getenv("GOLEAN_DOC_ESCAPE_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Input escapeFixture
		Want  string
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	for i, c := range cases {
		if got := observeEscape(t, c.Input); got != c.Want {
			t.Fatalf("case %d %+v: Go = %q, want %q", i, c.Input, got, c.Want)
		}
	}
}

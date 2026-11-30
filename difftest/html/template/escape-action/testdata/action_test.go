package template

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"testing"
	"text/template/parse"
)

func TestGoLeanEscapeAction(t *testing.T) {
	t.Setenv("GODEBUG", "htmlmetacontenturlescape=1")
	input, err := os.Open(os.Getenv("GOLEAN_ACTION_INPUT"))
	if err != nil {
		t.Fatal(err)
	}
	defer input.Close()
	output, err := os.Create(os.Getenv("GOLEAN_ACTION_OUTPUT"))
	if err != nil {
		t.Fatal(err)
	}
	defer output.Close()
	sources := []string{`{{.}}`, `{{$x := .}}`, `{{html .}}`, `{{html . | print}}`}
	nodes := make([]*parse.ActionNode, len(sources))
	for i, source := range sources {
		nodes[i] = Must(New("root").Parse(source)).Tree.Root.Nodes[0].(*parse.ActionNode)
	}
	rows := bufio.NewScanner(input)
	for rows.Scan() {
		var c context
		var mode int
		if _, err := fmt.Sscan(rows.Text(), &c.state, &c.delim, &c.urlPart, &mode); err != nil {
			t.Fatal(err)
		}
		e := makeEscaper(nil)
		node := nodes[mode]
		got := e.escapeAction(c, node)
		edit, queued := e.actionNodeEdits[node]
		result := "-"
		if queued {
			result = strings.Join(edit, ",")
		}
		result = fmt.Sprintf("%d %d %d|%s", got.state, got.delim, got.jsCtx, result)
		if got.err != nil {
			if queued || got.state != stateError || got.err.Node != node {
				t.Fatalf("row %q: wrong error or edit: %v, %v", rows.Text(), got.err, edit)
			}
			switch got.err.ErrorCode {
			case ErrPredefinedEscaper:
				result = "predefined"
			case ErrAmbigContext:
				result = "ambiguous"
			default:
				t.Fatalf("row %q: unexpected error %v", rows.Text(), got.err)
			}
		}
		if _, err := fmt.Fprintln(output, result); err != nil {
			t.Fatal(err)
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
}

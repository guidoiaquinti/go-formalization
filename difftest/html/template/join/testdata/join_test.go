package template

import (
	"bufio"
	"fmt"
	"os"
	"testing"
)

func TestGoLeanJoin(t *testing.T) {
	input, err := os.Open(os.Getenv("GOLEAN_JOIN_INPUT"))
	if err != nil {
		t.Fatal(err)
	}
	defer input.Close()
	output, err := os.Create(os.Getenv("GOLEAN_JOIN_OUTPUT"))
	if err != nil {
		t.Fatal(err)
	}
	defer output.Close()
	rows := bufio.NewScanner(input)
	for rows.Scan() {
		var a, b context
		if _, err := fmt.Sscan(rows.Text(), &a.state, &a.urlPart, &a.jsCtx, &a.delim,
			&b.state, &b.urlPart, &b.jsCtx, &b.delim); err != nil {
			t.Fatal(err)
		}
		got := join(a, b, nil, "if")
		if got.err != nil {
			if got.state != stateError || got.err.ErrorCode != ErrBranchEnd {
				t.Fatalf("row %q: unexpected error %v", rows.Text(), got.err)
			}
			_, err = fmt.Fprintln(output, "branch")
		} else {
			_, err = fmt.Fprintf(output, "%d %d %d %d\n", got.state, got.urlPart, got.jsCtx, got.delim)
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
}

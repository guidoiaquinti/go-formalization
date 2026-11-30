package runtime_test

import (
	"encoding/gob"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"testing"
)

const fatalSpanListRow = "GOLEAN_SPAN_LIST_FATAL_ROW"

type fixture struct {
	Op, List, Span, Variant uint8
	Left, Right             []uint8
	Want                    string
}

func TestGoLeanSpanList(t *testing.T) {
	if child := os.Getenv(fatalSpanListRow); child != "" {
		var row fixture
		fields := strings.Split(child, ",")
		if len(fields) != 3 {
			t.Fatalf("invalid fatal row %q", child)
		}
		if _, err := fmt.Sscanf(fields[0], "%d %d %d %d", &row.Op, &row.List, &row.Span, &row.Variant); err != nil {
			t.Fatalf("invalid fatal row: %v", err)
		}
		row.Left, row.Right = []uint8(fields[1]), []uint8(fields[2])
		runtime.GoLeanSpanList(row.Op, row.List, row.Span, row.Variant, row.Left, row.Right)
		t.Fatal("span-list call returned from fatal branch")
	}
	f, err := os.Open(os.Getenv("GOLEAN_SPAN_LIST_ROWS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	decoder := gob.NewDecoder(f)
	var count int
	if err := decoder.Decode(&count); err != nil || count < 1 {
		t.Fatalf("invalid row count %d: %v", count, err)
	}
	success := 0
	fatal := 0
	for i := range count {
		var row fixture
		if err := decoder.Decode(&row); err != nil {
			t.Fatalf("row %d: %v", i, err)
		}
		if strings.HasPrefix(row.Want, "fatal error:") {
			input := fmt.Sprintf("%d %d %d %d,%s,%s", row.Op, row.List, row.Span, row.Variant, row.Left, row.Right)
			executable, err := os.Executable()
			if err != nil {
				t.Fatal(err)
			}
			command := exec.Command(executable, "-test.run=^TestGoLeanSpanList$")
			command.Env = append(os.Environ(), fatalSpanListRow+"="+input, "GOTRACEBACK=none")
			output, err := command.CombinedOutput()
			var exit *exec.ExitError
			if !errors.As(err, &exit) || exit.ExitCode() != 2 || !strings.Contains(string(output), "\n"+row.Want+"\n") {
				t.Fatalf("row %d: expected %q, got %v, %q", i, row.Want, err, output)
			}
			fatal++
			continue
		}
		obs, heads, links := runtime.GoLeanSpanList(row.Op, row.List, row.Span, row.Variant, row.Left, row.Right)
		var got strings.Builder
		got.WriteString("-")
		if obs != -1 {
			got.Reset()
			fmt.Fprint(&got, obs == 1)
		}
		for j := 0; j < len(heads); j += 2 {
			fmt.Fprintf(&got, " %d:%d", heads[j], heads[j+1])
		}
		for j := 0; j < len(links); j += 3 {
			fmt.Fprintf(&got, " %d:%d:%d", links[j], links[j+1], links[j+2])
		}
		if got.String() != row.Want {
			t.Fatalf("row %d %+v: Go %q, Lean %q", i, row, got.String(), row.Want)
		}
		success++
	}
	if fatal != 8 {
		t.Fatalf("expected eight fatal cases, got %d", fatal)
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		t.Fatalf("expected end of rows: %v", err)
	}
	t.Logf("%d state snapshots and %d fatal subprocesses", success, fatal)
}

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

func TestGoLeanSpanListIndependent(t *testing.T) {
	const child = "GOLEAN_SPAN_LIST_REVIEW_CHILD"
	if args := os.Getenv(child); args != "" {
		var op, list, span, variant uint8
		var right string
		parts := strings.SplitN(args, ",", 2)
		if len(parts) != 2 {
			t.Fatal("invalid subprocess arguments")
		}
		right = parts[1]
		if _, err := fmt.Sscanf(parts[0], "%d %d %d %d", &op, &list, &span, &variant); err != nil {
			t.Fatal(err)
		}
		runtime.GoLeanSpanList(op, list, span, variant, nil, []uint8(right))
		t.Fatal("fatal guard returned")
	}
	f, err := os.Open(os.Getenv("GOLEAN_SPAN_LIST_REVIEW"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(f)
	var count int
	if err := dec.Decode(&count); err != nil || count != 12 {
		t.Fatalf("invalid row count %d: %v", count, err)
	}
	for i := range count {
		var r struct {
			Op, List, Span, Variant uint8
			Left, Right             []uint8
			Want                    string
		}
		if err := dec.Decode(&r); err != nil {
			t.Fatalf("row %d: %v", i, err)
		}
		const fatal = "fatal error: "
		if diagnostic, ok := strings.CutPrefix(r.Want, fatal); ok {
			cmd := exec.Command(os.Args[0], "-test.run=^TestGoLeanSpanListIndependent$")
			cmd.Env = append(os.Environ(), fmt.Sprintf("%s=%d %d %d %d,%s", child, r.Op, r.List, r.Span, r.Variant, r.Right))
			output, err := cmd.CombinedOutput()
			var exit *exec.ExitError
			if !errors.As(err, &exit) || exit.ExitCode() != 2 ||
				!strings.Contains(string(output), "runtime: failed "+diagnostic) ||
				!strings.Contains(string(output), "\n"+r.Want+"\n") {
				t.Fatalf("row %d: unexpected fatal subprocess result: %v\n%s", i, err, output)
			}
			continue
		}
		observation, h, links := runtime.GoLeanSpanList(r.Op, r.List, r.Span, r.Variant, r.Left, r.Right)
		observed := "-"
		if observation >= 0 {
			observed = fmt.Sprint(observation == 1)
		}
		got := fmt.Sprintf("%s %d:%d %d:%d", observed, h[0], h[1], h[2], h[3])
		for j := 0; j < len(links); j += 3 {
			got += fmt.Sprintf(" %d:%d:%d", links[j], links[j+1], links[j+2])
		}
		if got != r.Want {
			t.Fatalf("row %d: got %q, want %q", i, got, r.Want)
		}
	}
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		t.Fatalf("expected end of rows: %v", err)
	}
}

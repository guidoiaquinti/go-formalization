package main

import (
	"bytes"
	"errors"
	"fmt"
	"html/template"
	"log"
	text "text/template"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

var writeError = errors.New("golean writer rejected suffix")

type prefixWriter struct {
	output    bytes.Buffer
	remaining int
	calls     int
}

func (w *prefixWriter) Write(p []byte) (int, error) {
	w.calls++
	n := min(len(p), w.remaining)
	_, _ = w.output.Write(p[:n])
	w.remaining -= n
	if n < len(p) {
		return n, writeError
	}
	return n, nil
}

func main() {
	fixtures := []struct{ source, output, terminal string }{
		{`A{{.}}`, "A&lt;", "ok"},
		{`AB{{.Missing}}`, "AB", "runtime"},
		{`secret<script>`, "", "escape"},
		{"", "", "missing"},
	}
	var input bytes.Buffer
	var want []string
	for named, count := range []int{3, 4} {
		for fixture, tc := range fixtures[:count] {
			for _, capacity := range []int{0, 1, 2, 4, 5, 6} {
				fmt.Fprintln(&input, named, fixture, capacity)
				root := template.New("root")
				if named == 0 {
					template.Must(root.Parse(tc.source))
				} else {
					template.Must(root.Parse("wrong root"))
					if fixture != 3 {
						template.Must(root.New("target").Parse(tc.source))
					}
				}
				writer := prefixWriter{remaining: capacity}
				var err error
				if named == 0 {
					err = root.Execute(&writer, "<")
				} else {
					name := "target"
					if fixture == 3 {
						name = "missing"
					}
					err = root.ExecuteTemplate(&writer, name, "<")
				}
				expectedStatus := tc.terminal
				n := min(capacity, len(tc.output))
				if n < len(tc.output) {
					expectedStatus = "write"
				}
				status := "ok"
				var escapeErr *template.Error
				var execErr text.ExecError
				switch {
				case err == writeError:
					status = "write"
				case errors.As(err, &escapeErr) && escapeErr.ErrorCode == template.ErrEndContext:
					status = "escape"
				case err != nil && err.Error() == `html/template: "missing" is undefined`:
					status = "missing"
				case errors.As(err, &execErr):
					status = "runtime"
				case err != nil:
					log.Fatalf("fixture %d, capacity %d: unexpected error %v", fixture, capacity, err)
				}
				_, parseErr := root.Parse("new")
				const blocked = "html/template: cannot Parse after Execute"
				actual := fmt.Sprintf("%s|%s|%t", status, writer.output.String(), parseErr != nil && parseErr.Error() == blocked)
				expected := fmt.Sprintf("%s|%s|true", expectedStatus, tc.output[:n])
				if actual != expected || ((status == "escape" || status == "missing") && writer.calls != 0) {
					log.Fatalf("fixture %d, capacity %d: Go %q, want %q; writes %d", fixture, capacity, actual, expected, writer.calls)
				}
				want = append(want, expected)
			}
		}
	}
	for i, got := range check.LeanRows("godiff-html-template-template-execute", len(want), &input) {
		if got != want[i] {
			log.Fatalf("row %d: Lean %q, want %q", i+1, got, want[i])
		}
	}
	fmt.Printf("%d template execution cases passed\n", len(want))
}

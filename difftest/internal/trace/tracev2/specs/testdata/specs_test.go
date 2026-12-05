package tracev2_test

import (
	"bytes"
	"fmt"
	"internal/trace/tracev2"
	"os"
	"strconv"
	"strings"
	"testing"
)

func renderSpecList[T any](items []T, render func(T) string) string {
	if items == nil {
		return "-"
	}
	fields := make([]string, len(items))
	for i, item := range items {
		fields[i] = render(item)
	}
	return "+" + strings.Join(fields, ",")
}

func TestGoLeanTraceV2Specs(t *testing.T) {
	var rows bytes.Buffer
	specs := tracev2.Specs()
	for index, spec := range specs {
		fmt.Fprintf(&rows, "%d|%d n:%s %s %s %s %d %t %t %t %d\n",
			index, len(specs), spec.Name, renderSpecList(spec.Args, func(s string) string { return s }),
			renderSpecList(spec.StringIDs, strconv.Itoa), renderSpecList(spec.StackIDs, strconv.Itoa),
			spec.StartEv, spec.IsTimedEvent, spec.HasData, spec.IsStack, spec.Experiment)
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_TRACEV2_SPECS_ROWS"), rows.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
}

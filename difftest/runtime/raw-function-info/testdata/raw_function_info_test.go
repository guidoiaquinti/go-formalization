package runtime_test

import (
	"fmt"
	"os"
	"runtime"
	"strings"
	"testing"
)

func TestGoLeanRawFunctionInfo(t *testing.T) {
	windows, cases := runtime.GoLeanRawFunctionInfoCases()
	if len(windows) == 0 || len(cases) <= 2 {
		t.Fatal("missing linked function metadata")
	}
	t.Logf("%d linked PC table windows and %d linked entries", len(windows), len(cases)-2)
	var rows strings.Builder
	var moduleData strings.Builder
	for _, window := range windows {
		fmt.Fprintf(&moduleData, " %d %d %d", window.Low, window.High, window.Identity)
	}
	for i, c := range cases {
		if c.Output != c.Input || c.Module != c.Want {
			t.Fatalf("case %d: pointer preserved=%t module=%d want %d", i, c.Output == c.Input, c.Module, c.Want)
		}
		fmt.Fprintf(&rows, "%d%s|%d:%d\n", c.Input, moduleData.String(), c.Output, c.Module)
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_RUNTIME_RAW_FUNCTION_INFO"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}

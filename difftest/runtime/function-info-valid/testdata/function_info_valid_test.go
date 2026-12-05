package runtime_test

import (
	"fmt"
	"os"
	"runtime"
	"strings"
	"testing"
)

func TestGoLeanFunctionInfoValid(t *testing.T) {
	var rows strings.Builder
	for i, got := range runtime.GoLeanFunctionInfoValidCases() {
		fmt.Fprintf(&rows, "%d %d|%t\n", i/2, i%2, got)
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_RUNTIME_FUNCTION_INFO_VALID"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}

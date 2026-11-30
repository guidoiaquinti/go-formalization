package syntax

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"testing"
)

func TestGoLeanSyntaxExprFlags(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_SYNTAX_EXPR_FLAGS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	fields := []struct {
		read func(exprFlags) bool
		set  func(*exprFlags)
	}{
		{exprFlags.IsVoid, (*exprFlags).SetIsVoid},
		{exprFlags.IsType, (*exprFlags).SetIsType},
		{exprFlags.IsBuiltin, (*exprFlags).SetIsBuiltin},
		{exprFlags.IsValue, (*exprFlags).SetIsValue},
		{exprFlags.IsNil, (*exprFlags).SetIsNil},
		{exprFlags.Addressable, (*exprFlags).SetAddressable},
		{exprFlags.Assignable, (*exprFlags).SetAssignable},
		{exprFlags.HasOk, (*exprFlags).SetHasOk},
		{exprFlags.IsRuntimeHelper, (*exprFlags).SetIsRuntimeHelper},
	}
	rows := bufio.NewScanner(f)
	for flags := range 1 << 16 {
		if !rows.Scan() {
			t.Fatalf("missing expectation for %#x: %v", flags, rows.Err())
		}
		var actual []string
		for _, field := range fields {
			word := exprFlags(flags)
			read := 0
			if field.read(word) {
				read = 1
			}
			field.set(&word)
			actual = append(actual, fmt.Sprintf("%d:%d", read, word))
		}
		if got := strings.Join(actual, ","); got != rows.Text() {
			t.Fatalf("word %#x: got %q, want %q", flags, got, rows.Text())
		}
	}
	if rows.Scan() || rows.Err() != nil {
		t.Fatalf("unexpected trailing fixture: %v", rows.Err())
	}
	t.Log("65,536 pinned syntax metadata words per declaration")
}

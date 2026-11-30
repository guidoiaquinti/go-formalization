package syntax

import (
	"fmt"
	"os"
	"strings"
	"testing"
)

func TestGoLeanExprFlagsLiterals(t *testing.T) {
	getters := []func(exprFlags) bool{
		exprFlags.IsVoid, exprFlags.IsType, exprFlags.IsBuiltin, exprFlags.IsValue,
		exprFlags.IsNil, exprFlags.Addressable, exprFlags.Assignable, exprFlags.HasOk, exprFlags.IsRuntimeHelper,
	}
	setters := []func(*exprFlags){
		(*exprFlags).SetIsVoid, (*exprFlags).SetIsType, (*exprFlags).SetIsBuiltin, (*exprFlags).SetIsValue,
		(*exprFlags).SetIsNil, (*exprFlags).SetAddressable, (*exprFlags).SetAssignable, (*exprFlags).SetHasOk,
		(*exprFlags).SetIsRuntimeHelper,
	}
	for _, row := range strings.Split(strings.TrimSpace(os.Getenv("GOLEAN_EXPR_FLAGS_REVIEW")), "\n") {
		var flags uint16
		var want string
		if _, err := fmt.Sscan(row, &flags, &want); err != nil {
			t.Fatal(err)
		}
		var got []string
		for i, get := range getters {
			v := exprFlags(flags)
			read := 0
			if get(v) {
				read = 1
			}
			setters[i](&v)
			got = append(got, fmt.Sprintf("%d:%d", read, v))
			first := v
			setters[i](&v)
			if v != first || !get(v) {
				t.Fatalf("setter %d is not idempotent or failed to set its flag", i)
			}
		}
		if text := strings.Join(got, ","); text != want {
			t.Fatalf("word %#x: %s, want %s", flags, text, want)
		}
	}
}

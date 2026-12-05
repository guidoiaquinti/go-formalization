package runtime_test

import (
	"fmt"
	"os"
	"runtime"
	"strings"
	"testing"
)

//go:noinline
func goLeanFunctionLineFirst() uintptr {
//line /fixture/alpha.go:410
	pc, _, _, _ := runtime.Caller(0)
	return pc
}

//go:noinline
func goLeanFunctionLineSecond() uintptr {
//line /fixture/beta.go:713
	pc, _, _, _ := runtime.Caller(0)
	return pc
}

//go:noinline
func goLeanFunctionLineThird() uintptr {
//line /fixture/gamma.go:1007
	pc, _, _, _ := runtime.Caller(0)
	return pc
}

//line function_line_lookup_test.go:35
func TestGoLeanFunctionLineLookup(t *testing.T) {
	var rows strings.Builder
	write := func(valid bool, profile runtime.GoLeanFunctionLineProfile, resolved, file string, line int32) {
		t.Helper()
		if profile.File != file || profile.Line != line {
			t.Fatalf("profile %+v: want %q:%d", profile, file, line)
		}
		flag := 0
		if valid {
			flag = 1
		}
		fmt.Fprintf(&rows, "%d %d %d %d", flag, profile.Number, profile.ResolvedLine, profile.TableBytes)
		for i := range len(resolved) {
			fmt.Fprintf(&rows, " %d", resolved[i])
		}
		fmt.Fprintf(&rows, "|%d:", profile.Line)
		for i := range len(profile.File) {
			if i != 0 {
				fmt.Fprint(&rows, ",")
			}
			fmt.Fprint(&rows, profile.File[i])
		}
		fmt.Fprintln(&rows)
	}
	for _, strict := range []bool{false, true} {
		write(false, runtime.GoLeanFunctionLineLookup(0, false, false, false, strict), "", "?", 0)
		for _, fixture := range []struct {
			pc   uintptr
			file string
			line int32
		}{
			{goLeanFunctionLineFirst(), "/fixture/alpha.go", 410},
			{goLeanFunctionLineSecond(), "/fixture/beta.go", 713},
			{goLeanFunctionLineThird(), "/fixture/gamma.go", 1007},
		} {
			for _, fileStream := range []bool{false, true} {
				for _, lineStream := range []bool{false, true} {
					p := runtime.GoLeanFunctionLineLookup(fixture.pc, true, fileStream, lineStream, strict)
					if (p.Number != -1) != fileStream || (p.ResolvedLine != -1) != lineStream ||
						(lineStream && p.ResolvedLine != fixture.line) {
						t.Fatalf("unexpected decoded profile: %+v", p)
					}
					wantFile, wantLine := "?", int32(0)
					if fileStream && lineStream {
						wantFile, wantLine = fixture.file, fixture.line
					}
					write(true, p, fixture.file, wantFile, wantLine)
				}
			}
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_RUNTIME_FUNCTION_LINE_LOOKUP"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}

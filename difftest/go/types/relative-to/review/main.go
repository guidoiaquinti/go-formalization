package main

import (
	"fmt"
	"go/types"
	"log"
	"runtime"
)

func nilArgumentPanics(qualify types.Qualifier) (runtimePanic bool) {
	defer func() {
		_, runtimePanic = recover().(runtime.Error)
	}()
	qualify(nil)
	return false
}

func main() {
	const path = "example.invalid/\xff"
	reference := types.NewPackage(path, "same")
	qualify := types.RelativeTo(reference)
	if types.RelativeTo(nil) != nil || qualify == nil || !nilArgumentPanics(qualify) {
		log.Fatal("unexpected nil reference or callback behavior")
	}
	cases := []struct {
		pkg  *types.Package
		want string
	}{
		{reference, ""},
		{types.NewPackage(path, "same"), path},
		{types.NewPackage("other/path", "same"), "other/path"},
	}
	var equalPathFailures int
	for _, c := range cases {
		if got := qualify(c.pkg); got != c.want {
			log.Fatalf("qualification = %q, want %q", got, c.want)
		}
		fromPathEquality := c.pkg.Path()
		if fromPathEquality == reference.Path() {
			fromPathEquality = ""
		}
		if fromPathEquality != c.want {
			equalPathFailures++
		}
	}
	if equalPathFailures != 1 {
		log.Fatalf("path-equality mutant failed %d cases, want 1", equalPathFailures)
	}
	fmt.Println("Five RelativeTo controls passed; path equality failed the distinct equal-path case.")
}

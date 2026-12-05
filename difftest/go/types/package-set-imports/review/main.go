package main

import (
	"fmt"
	"go/types"
	"log"
	"runtime"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func observesSetImports(set func(*types.Package, []*types.Package)) string {
	owner := types.NewPackage("review/owner", "owner")
	owner.MarkComplete()
	scope := owner.Scope()
	a := types.NewPackage("review/identity", "same")
	b := types.NewPackage("review/identity", "same")
	replacement := types.NewPackage("review/identity", "same")
	first := []*types.Package{nil, a, b, nil}
	set(owner, first[1:3:4])
	got := owner.Imports()
	if len(got) != 2 || cap(got) != 3 || got[0] != a || got[1] != b {
		return "header or identity order"
	}
	first[1] = replacement
	if got[0] != replacement {
		return "copied backing store"
	}
	got[:cap(got)][2] = b
	if first[3] != b {
		return "missing spare-capacity alias"
	}
	second := []*types.Package{nil, a, b}
	set(owner, second[1:1:3])
	empty := owner.Imports()
	if empty == nil || len(empty) != 0 || cap(empty) != 2 {
		return "lost nonnil empty header"
	}
	empty[:cap(empty)][1] = replacement
	if second[2] != replacement || first[3] != b {
		return "failed to replace backing store"
	}
	set(owner, nil)
	if owner.Imports() != nil {
		return "lost nil header"
	}
	if owner.Scope() != scope || owner.Path() != "review/owner" || owner.Name() != "owner" || !owner.Complete() || owner.GoVersion() != "" {
		return "changed other fields"
	}
	return ""
}

func nilReceiverPanics() (panicked bool) {
	defer func() { _, panicked = recover().(runtime.Error) }()
	(*types.Package)(nil).SetImports(nil)
	return false
}

func main() {
	if issue := observesSetImports((*types.Package).SetImports); issue != "" {
		log.Fatal(issue)
	}
	if !nilReceiverPanics() {
		log.Fatal("typed nil receiver did not panic")
	}
	copying := func(owner *types.Package, view []*types.Package) {
		if view != nil {
			backing := make([]*types.Package, len(view), cap(view))
			copy(backing, view)
			view = backing
		}
		owner.SetImports(view)
	}
	if got := observesSetImports(copying); got != "copied backing store" {
		log.Fatalf("copying mutant diagnostic = %q", got)
	}
	normalizeEmpty := func(owner *types.Package, view []*types.Package) {
		if len(view) == 0 {
			view = nil
		}
		owner.SetImports(view)
	}
	if got := observesSetImports(normalizeEmpty); got != "lost nonnil empty header" {
		log.Fatalf("empty-to-nil mutant diagnostic = %q", got)
	}

	const input = "1 1 4 4 0 0 2\n0 2 2 2 -1 -1 -1\n1 -1 -1 -1 1 4 4\n-2\n"
	wants := []string{"1:3,12,13,14;1:2", "0:0;0:nil", "1:nil;1:3,22,23,24", "panic"}
	for i, got := range check.LeanRows("godiff-go-types-package-set-imports", len(wants), strings.NewReader(input)) {
		if got != wants[i] {
			log.Fatalf("Lean row %d = %q, want %q", i, got, wants[i])
		}
	}
	fmt.Println("Go passed slice header and alias controls, and Lean passed four independent rows")
}

package main

import (
	"fmt"
	"go/types"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	owner := types.NewPackage("example/owner", "owner")
	first := types.NewPackage("example/shared", "same")
	second := types.NewPackage("example/shared", "same")
	third := types.NewPackage("example/third", "third")
	backing := []*types.Package{nil, second, first, third}
	owner.SetImports(backing[1:3:4])
	got := owner.Imports()
	if len(got) != 2 || cap(got) != 3 || got[0] != second || got[1] != first {
		log.Fatalf("imports did not preserve slice header and pointer order")
	}
	got[:3][2] = first
	if backing[3] != first {
		log.Fatal("write through spare capacity failed to reach the original backing")
	}
	backing[1] = third
	if got[0] != third || owner.Imports()[0] != third {
		log.Fatal("mutation of backing did not reach returned views")
	}

	want := []string{"3,22,11", "2", "nil", "panic"}
	rows := "3 22 11\n2\n-1\n-2\n"
	for i, got := range check.LeanRows("godiff-go-types-package-imports", len(want), strings.NewReader(rows)) {
		if got != want[i] {
			log.Fatalf("imports control %d: got %q, want %q", i+1, got, want[i])
		}
	}
	fmt.Println("Go and Lean passed import identity, capacity and alias controls")
}

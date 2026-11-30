package main

import (
	"fmt"
	"go/types"
	"log"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func observe(obj *types.TypeName) (result string) {
	defer func() {
		if recover() != nil {
			result = "panic"
		}
	}()
	return strconv.FormatBool(obj.IsAlias())
}

func main() {
	name := func(pkg *types.Package, label string, typ types.Type) *types.TypeName {
		return types.NewTypeName(13, pkg, label, typ)
	}
	twinUnsafe := types.NewPackage("unsafe", "unsafe")
	byteType := types.Universe.Lookup("byte").Type()
	runeType := types.Universe.Lookup("rune").Type()
	namedOwner := name(nil, "Named", nil)
	named := types.NewNamed(namedOwner, types.Typ[types.Int], nil)
	paramOwner := name(nil, "Param", nil)
	param := types.NewTypeParam(paramOwner, types.Universe.Lookup("any").Type())
	rows := []struct {
		label             string
		obj               *types.TypeName
		wire, want, wrong string
	}{
		{"canonical unsafe pointer", name(types.Unsafe, "Pointer", types.Typ[types.UnsafePointer]), "1 1 1 0", "false", "true"},
		{"distinct unsafe package", name(twinUnsafe, "Pointer", types.Typ[types.UnsafePointer]), "2 1 1 0", "true", "false"},
		{"universe byte", name(nil, "byte", byteType), "0 1 1 1", "true", "false"},
		{"universe rune", name(nil, "rune", runeType), "0 1 1 1", "true", "false"},
		{"real uint8", name(nil, "uint8", types.Typ[types.Uint8]), "0 1 1 0", "false", "true"},
		{"same name different named owner", name(nil, "Named", named), "0 3 0 0", "true", "false"},
		{"parameter owner", paramOwner, "0 4 1 0", "false", "true"},
		{"same name different parameter owner", name(nil, "Param", param), "0 4 0 0", "true", "false"},
		{"typed nil basic short circuit", name(twinUnsafe, "Basic", (*types.Basic)(nil)), "2 2 0 0", "true", "panic"},
		{"typed nil basic dereference", name(nil, "Basic", (*types.Basic)(nil)), "0 2 0 0", "panic", "true"},
		{"typed nil named dereference", name(types.Unsafe, "Named", (*types.Named)(nil)), "1 6 0 0", "panic", "false"},
		{"typed nil parameter dereference", name(twinUnsafe, "Param", (*types.TypeParam)(nil)), "2 7 0 0", "panic", "true"},
		{"typed nil alias default", name(nil, "Alias", (*types.Alias)(nil)), "0 5 0 0", "true", "panic"},
		{"nil receiver", nil, "0 8 0 0", "panic", "false"},
	}
	var input strings.Builder
	for _, row := range rows {
		if got := observe(row.obj); got != row.want {
			log.Fatalf("%s: pinned Go = %q, want %q", row.label, got, row.want)
		}
		fmt.Fprintln(&input, row.wire)
	}
	for i, got := range check.LeanRows("godiff-go-types-type-name-alias", len(rows), strings.NewReader(input.String())) {
		row := rows[i]
		if got != row.want || got == row.wrong {
			log.Fatalf("%s: Lean = %q, want %q, altered outcome %q", row.label, got, row.want, row.wrong)
		}
	}
	log.Printf("%d independent literal TypeName cases rejected %d altered outcomes", len(rows), len(rows))
}

package ld

import (
	"bufio"
	"cmd/link/internal/loader"
	"cmd/link/internal/sym"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
)

func registrationInts[T ~int32 | ~int](values []T) string {
	strs := make([]string, len(values))
	for i, value := range values {
		strs[i] = strconv.FormatInt(int64(value), 10)
	}
	return "[" + strings.Join(strs, ",") + "]"
}

func TestGoLeanLinkerSymbolRegistration(t *testing.T) {
	file, err := os.Create(os.Getenv("GOLEAN_LINKER_SYMBOL_REGISTRATION"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	out := bufio.NewWriter(file)
	oldOrder, oldNext, oldKinds, oldLabels := sortsym, nsortsym, nkind, isLabel
	defer func() { sortsym, nsortsym, nkind, isLabel = oldOrder, oldNext, oldKinds, oldLabels }()
	ldr := loader.NewLoader(0, &loader.ErrorReporter{})
	kinds := []sym.SymKind{sym.SDATA, sym.STEXT, sym.STEXT, sym.SDYNIMPORT, sym.SHOSTOBJ, sym.SUNDEFEXT}
	symbols := make([]loader.Sym, len(kinds))
	ids := make(map[loader.Sym]int, len(kinds))
	for i, kind := range kinds {
		builder := ldr.CreateSymForUpdate(fmt.Sprintf("fixture.symbol.%d", i), 0)
		builder.SetType(kind)
		s := builder.Sym()
		symbols[i], ids[s] = s, i
		ldr.SetAttrCgoExportStatic(s, i == 1 || i == 3)
		ldr.SetAttrCgoExportDynamic(s, i == 2)
	}
	prefixes := [][]int{nil, {2, 9}, {0, 3, 3, 6, 11}}
	sortsym, isLabel = nil, make(map[loader.Sym]bool, len(symbols))
	add := func(pre int, ops []int) {
		t.Helper()
		sortsym, nsortsym, nkind = sortsym[:0], 0, [NumSymKind]int{}
		clear(isLabel)
		for _, symbol := range symbols {
			ldr.SetSymDynid(symbol, -1)
		}
		for _, actions := range [][]int{prefixes[pre], ops} {
			for _, op := range actions {
				s := symbols[op%len(symbols)]
				if op < len(symbols) {
					AddMachoSym(ldr, s)
				} else {
					AddPELabelSym(ldr, s)
				}
			}
		}
		ordered := make([]int, len(sortsym))
		for i, symbol := range sortsym {
			id, ok := ids[symbol]
			if !ok {
				t.Fatal("foreign symbol added to Mach-O registration list")
			}
			ordered[i] = id
		}
		dynIDs := make([]int32, len(symbols))
		labels := make([]int, len(symbols))
		for i, symbol := range symbols {
			dynIDs[i] = ldr.SymDynid(symbol)
			if isLabel[symbol] {
				labels[i] = 1
			}
		}
		if nsortsym != len(sortsym) || nsortsym != nkind[0]+nkind[1]+nkind[2] {
			t.Fatal("Mach-O registration counts disagree")
		}
		fmt.Fprintf(out, "%d", pre)
		for _, op := range ops {
			fmt.Fprintf(out, " %d", op)
		}
		fmt.Fprintf(out, "\t%d|%s|%s|%s|%s\n", nsortsym, registrationInts(ordered),
			registrationInts(nkind[:]), registrationInts(dynIDs), registrationInts(labels))
	}
	var walk func(pre int, ops []int)
	walk = func(pre int, ops []int) {
		add(pre, ops)
		if len(ops) == 4 {
			return
		}
		for op := range 2 * len(symbols) {
			walk(pre, append(ops, op))
		}
	}
	for pre := range prefixes {
		walk(pre, make([]int, 0, 4))
	}
	if err := out.Flush(); err != nil {
		t.Fatal(err)
	}
}

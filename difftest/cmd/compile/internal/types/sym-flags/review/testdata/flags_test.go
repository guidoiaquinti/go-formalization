package types

import (
	"fmt"
	"os"
	"strings"
	"testing"
)

func TestGoLeanSymFlagLiterals(t *testing.T) {
	fields := []struct {
		get func(*Sym) bool
		set func(*Sym, bool)
	}{
		{(*Sym).OnExportList, (*Sym).SetOnExportList},
		{(*Sym).Uniq, (*Sym).SetUniq},
		{(*Sym).Siggen, (*Sym).SetSiggen},
		{(*Sym).Asm, (*Sym).SetAsm},
		{(*Sym).Func, (*Sym).SetFunc},
	}
	for _, row := range strings.Split(strings.TrimSpace(os.Getenv("GOLEAN_SYM_FLAGS_REVIEW")), "\n") {
		var flags uint8
		var next uint8
		var want string
		if _, err := fmt.Sscan(row, &flags, &next, &want); err != nil {
			t.Fatal(err)
		}
		var out []string
		for i, f := range fields {
			n := &Sym{flags: bitset8(flags), Name: "alpha", Linkname: "meta.alpha"}
			before := f.get(n)
			old := 0
			if before {
				old = 1
			}
			f.set(n, next != 0)
			out = append(out, fmt.Sprintf("%d:%d", old, n.flags))
			first := n.flags
			f.set(n, next != 0)
			if n.flags != first || f.get(n) != (next != 0) {
				t.Fatalf("flag %d setter not idempotent or getter disagreed", i)
			}
			f.set(n, before)
			if n.flags != bitset8(flags) || n.Name != "alpha" || n.Linkname != "meta.alpha" {
				t.Fatalf("flag %d failed to preserve or restore metadata", i)
			}
		}
		if got := strings.Join(out, ","); got != want {
			t.Fatalf("word %#x -> %d: %q, want %q", flags, next, got, want)
		}
	}
}

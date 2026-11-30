package types

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"testing"
)

func TestGoLeanSymFlags(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_COMPILER_SYM_FLAGS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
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
	rows := bufio.NewScanner(f)
	for flags := range 1 << 8 {
		for replacement := range 2 {
			if !rows.Scan() {
				t.Fatalf("missing expectation for %#x -> %d: %v", flags, replacement, rows.Err())
			}
			var got []string
			for _, field := range fields {
				instance := Sym{flags: bitset8(flags), Name: "Sample", Linkname: "metadata.Sample"}
				old := 0
				if field.get(&instance) {
					old = 1
				}
				if instance.flags != bitset8(flags) || instance.Name != "Sample" || instance.Linkname != "metadata.Sample" {
					t.Fatalf("getter modified state for %#x", flags)
				}
				field.set(&instance, replacement != 0)
				if instance.Name != "Sample" || instance.Linkname != "metadata.Sample" {
					t.Fatalf("setter modified identity metadata for %#x", flags)
				}
				got = append(got, fmt.Sprintf("%d:%d", old, instance.flags))
			}
			if actual := strings.Join(got, ","); actual != rows.Text() {
				t.Fatalf("word %#x -> %d: got %q, want %q", flags, replacement, actual, rows.Text())
			}
		}
	}
	if rows.Scan() || rows.Err() != nil {
		t.Fatalf("unexpected trailing fixture: %v", rows.Err())
	}
	t.Log("512 pinned read and update scenarios per flag")
}

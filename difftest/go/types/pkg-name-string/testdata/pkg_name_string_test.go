package types

import (
	"bufio"
	"fmt"
	"os"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanTypesPkgNameString(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_TYPES_PKG_NAME_STRING"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := bufio.NewWriter(f)
	owners := []*Package{nil, NewPackage("owner/unrelated", "owner"), NewPackage("名", "owner2")}
	texts := []string{"", "p", "other", ".", "_", "名", "probe/simple", "probe/café", "dir/with space",
		"dir/\"quoted\"", "dir/\\backslash", "dir/\x00control", "dir/\tnewline\n", "dir/\xffraw", "dir/\u2028sep"}
	writeBytes := func(s string, present bool) {
		if !present {
			fmt.Fprint(rows, " -1")
			return
		}
		fmt.Fprintf(rows, " %d", len(s))
		for i := range len(s) {
			fmt.Fprintf(rows, " %d", s[i])
		}
	}
	add := func(obj *PkgName, name string, owner, imported *Package, expected string) {
		t.Helper()
		var got string
		var raised any
		func() {
			defer func() { raised = recover() }()
			got = obj.String()
		}()
		switch {
		case obj == nil:
			fmt.Fprint(rows, "-1")
		default:
			writeBytes(name, true)
			path, ownerPath, importedName := "", "", ""
			if imported != nil {
				path, importedName = imported.Path(), imported.Name()
			}
			if owner != nil {
				ownerPath = owner.Path()
			}
			writeBytes(path, imported != nil)
			writeBytes(ownerPath, owner != nil)
			writeBytes(importedName, imported != nil)
		}
		if expected == "panic" {
			if _, ok := raised.(runtime.Error); !ok {
				t.Fatalf("expected RuntimeError, got %T %v", raised, raised)
			}
			fmt.Fprintln(rows, "|panic")
			return
		}
		if raised != nil || got != expected {
			t.Fatalf("name %q owner %v import %v: got %q with panic %v, want %q", name, owner, imported, got, raised, expected)
		}
		decoded := make([]string, len(got))
		for i := range len(got) {
			decoded[i] = strconv.Itoa(int(got[i]))
		}
		fmt.Fprintf(rows, "|%s\n", strings.Join(decoded, ","))
	}
	for _, name := range []string{"p", "other", ".", "_", "名", ""} {
		for _, owner := range owners {
			for index, path := range texts {
				declared := []string{"DeclaredAtImport", "different", "p"}[index%3]
				imported := NewPackage(path, declared)
				want := "package " + name
				if path != "" && path != name {
					want += " (" + strconv.Quote(path) + ")"
				}
				add(NewPkgName(1, owner, name, imported), name, owner, imported, want)
			}
			add(NewPkgName(1, owner, name, nil), name, owner, nil, "panic")
		}
	}
	add(nil, "", nil, nil, "panic")
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}

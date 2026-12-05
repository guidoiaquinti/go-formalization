package ld

import (
	"bufio"
	"cmd/internal/objabi"
	"cmd/internal/sys"
	"cmd/link/internal/loader"
	"cmd/link/internal/sym"
	"debug/elf"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func elfDynamicBytes(data []byte) string {
	strs := make([]string, len(data))
	for i, value := range data {
		strs[i] = strconv.Itoa(int(value))
	}
	return "[" + strings.Join(strs, ",") + "]"
}

func TestGoLeanLinkerELFDynamic(t *testing.T) {
	file, err := os.Create(os.Getenv("GOLEAN_LINKER_ELF_DYNAMIC"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	out := bufio.NewWriter(file)
	diag, err := os.CreateTemp(filepath.Dir(file.Name()), "diagnostic-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(diag.Name())
	defer diag.Close()
	oldELF64, oldCounter, oldSeen, oldStderr := elf64, Nelfsym, seenlib, os.Stderr
	defer func() { elf64, Nelfsym, seenlib, os.Stderr = oldELF64, oldCounter, oldSeen, oldStderr }()
	os.Stderr = diag
	seenlib = make(map[string]bool)
	errors := 0
	ldr := loader.NewLoader(0, &loader.ErrorReporter{AfterErrorAction: func() { errors++ }})
	direct := ldr.CreateSymForUpdate("fixture.direct", 0)
	address := ldr.CreateSymForUpdate("fixture.address", 0)
	symbol := ldr.CreateSymForUpdate("fixture.symbol", 0)
	dynamic := ldr.CreateSymForUpdate(".dynamic", 0)
	dynSym := ldr.CreateSymForUpdate(".dynsym", 0)
	dynStr := ldr.CreateSymForUpdate(".dynstr", 0)
	syms := &ArchSyms{Dynamic: dynamic.Sym(), DynSym: dynSym.Sym(), DynStr: dynStr.Sym()}
	relocation := func(from *loader.SymbolBuilder, add int64, width int) string {
		t.Helper()
		rs := ldr.Relocs(from.Sym())
		if rs.Count() == 0 {
			return "-"
		}
		r := rs.At(0)
		if rs.Count() != 1 || r.Sym() != symbol.Sym() || r.Type() != objabi.R_ADDR ||
			r.Add() != add || int(r.Siz()) != width {
			t.Fatal("unexpected symbol relocation")
		}
		return fmt.Sprintf("%d:%d:%d", r.Off(), r.Siz(), r.Add())
	}
	add := func(wide, little int, tag elf.DynTag, value uint64, offset int64, target, external int,
		dynID int32, counter, size, text, library, seen int) {
		t.Helper()
		elf64, Nelfsym, errors = wide == 1, counter, 0
		clear(seenlib)
		if seen == 1 {
			seenlib["libfixture.so"] = true
		}
		arch := sys.ArchMIPS
		if little == 1 {
			arch = sys.Arch386
		}
		if elf64 {
			arch = sys.ArchPPC64
			if little == 1 {
				arch = sys.ArchAMD64
			}
		}
		for _, builder := range []*loader.SymbolBuilder{direct, address, dynamic, dynSym, dynStr} {
			builder.SetData(nil)
			builder.SetSize(0)
			builder.ResetRelocs()
		}
		symbol.SetType(sym.SDYNIMPORT)
		if text != 0 {
			symbol.SetType(sym.STEXT)
		}
		ldr.SetAttrCgoExportStatic(symbol.Sym(), text == 1)
		ldr.SetAttrCgoExportDynamic(symbol.Sym(), text == 2)
		symbol.SetData(make([]byte, size))
		symbol.SetSize(int64(size))
		lib := ""
		if library == 1 {
			lib = "libfixture.so"
		}
		symbol.SetDynimplib(lib)
		ldr.SetSymDynid(symbol.Sym(), dynID)
		direct.AddUint8(42)
		address.AddUint8(42)
		ctxt := &Link{Target: Target{Arch: arch, HeadType: objabi.Hlinux, IsELF: target == 0, LinkMode: LinkInternal}}
		switch target {
		case 1:
			ctxt.HeadType = objabi.Hdarwin
		case 2:
			ctxt.HeadType = objabi.Hwindows
		case 3:
			ctxt.HeadType = objabi.Hplan9
		}
		if external == 1 {
			ctxt.LinkMode = LinkExternal
		}
		Elfwritedynent(arch, direct, tag, value)
		Elfwritedynentsymplus(ctxt, address, tag, symbol.Sym(), offset)
		if literalRelocs := ldr.Relocs(direct.Sym()); literalRelocs.Count() != 0 {
			t.Fatal("literal dynamic entry created a relocation")
		}
		addressReloc := relocation(address, offset, arch.PtrSize)
		Adddynsym(ldr, &ctxt.Target, syms, symbol.Sym())
		dynReloc := relocation(dynSym, 0, arch.PtrSize)
		fmt.Fprintf(out, "%d %d %d %d %d %d %d %d %d %d %d %d %d\t", wide, little, tag, value, offset,
			target, external, dynID, counter, size, text, library, seen)
		fmt.Fprintf(out, "%s|%s:%s|%d:%d:%d:%s:%s:%s:%s\n", elfDynamicBytes(ldr.Data(direct.Sym())),
			elfDynamicBytes(ldr.Data(address.Sym())), addressReloc, ldr.SymDynid(symbol.Sym()), Nelfsym, errors,
			elfDynamicBytes(ldr.Data(dynSym.Sym())), elfDynamicBytes(ldr.Data(dynStr.Sym())),
			elfDynamicBytes(ldr.Data(dynamic.Sym())), dynReloc)
	}
	tags := []elf.DynTag{elf.DT_NULL, elf.DT_NEEDED, elf.DT_SONAME, elf.DT_STRTAB, elf.DT_RELA, elf.DT_VERNEEDNUM}
	for wide := range 2 {
		for little := range 2 {
			for target := range 4 {
				for external := range 2 {
					for _, dynID := range []int32{-1, 3} {
						for i, tag := range tags {
							add(wide, little, tag, math.MaxUint64, int64(i)-3, target, external, dynID,
								7, i, i%3, (i/2)%2, (i/3)%2)
						}
					}
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			target := 0
			if random.IntN(2) == 0 {
				target = random.IntN(4)
			}
			add(random.IntN(2), random.IntN(2), tags[random.IntN(len(tags))], random.Uint64(),
				int64(random.IntN(257)-128), target, random.IntN(2), int32(random.IntN(3)-1),
				1+random.IntN(30), random.IntN(20), random.IntN(3), random.IntN(2), random.IntN(2))
		}
	}
	content, err := os.ReadFile(diag.Name())
	if err != nil || !strings.Contains(string(content), "adddynsym: missed symbol") ||
		!strings.Contains(string(content), "adddynsym: unsupported binary format") {
		t.Fatalf("adddynsym diagnostics missing: %v", err)
	}
	if err := out.Flush(); err != nil {
		t.Fatal(err)
	}
}

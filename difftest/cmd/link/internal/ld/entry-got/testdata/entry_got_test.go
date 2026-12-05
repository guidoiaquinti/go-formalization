package ld

import (
	"bufio"
	"bytes"
	"cmd/internal/objabi"
	"cmd/internal/sys"
	"cmd/link/internal/loader"
	"cmd/link/internal/sym"
	"encoding/binary"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func entryGotValue(ctxt *Link) (result int64, panicked bool) {
	defer func() {
		if fail := recover(); fail != nil {
			if _, ok := fail.(runtime.Error); !ok {
				panic(fail)
			}
			panicked = true
		}
	}()
	return Entryvalue(ctxt), false
}

func TestGoLeanLinkerEntryGOT(t *testing.T) {
	file, err := os.Create(os.Getenv("GOLEAN_LINKER_ENTRY_GOT"))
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
	oldEntry, oldText, oldErrors, oldH, oldELF64, oldCounter, oldStderr :=
		*flagEntrySymbol, *FlagTextAddr, nerrors, *flagH, elf64, Nelfsym, os.Stderr
	defer func() {
		*flagEntrySymbol, *FlagTextAddr, nerrors, *flagH, elf64, Nelfsym, os.Stderr =
			oldEntry, oldText, oldErrors, oldH, oldELF64, oldCounter, oldStderr
	}()
	os.Stderr = diag
	*flagH = false
	report := &loader.ErrorReporter{AfterErrorAction: afterErrorAction}
	entryLoader := loader.NewLoader(0, report)
	entrySym := entryLoader.CreateSymForUpdate("ordinary.entry", 0)
	ctxt := &Link{loader: entryLoader}
	// Configure genuine ELF target descriptors and loader-backed metadata.
	gotReport := &loader.ErrorReporter{AfterErrorAction: func() { t.Fatal("GOT setup reported a linker error") }}
	ldr := loader.NewLoader(0, gotReport)
	got := ldr.CreateSymForUpdate(".got", 0)
	rel := ldr.CreateSymForUpdate(".rel", 0)
	rela := ldr.CreateSymForUpdate(".rela", 0)
	dynSym := ldr.CreateSymForUpdate(".dynsym", 0)
	dynStr := ldr.CreateSymForUpdate(".dynstr", 0)
	imported := ldr.CreateSymForUpdate("import.fixture", 0)
	imported.SetType(sym.SDYNIMPORT)
	imported.SetExtname("import.fixture")
	add := func(global, local int32, kind int, entry string, value, textAddress int64, aix, wide int,
		slot int32, length int, relocType uint32, dynID int32, needs int, counter int) {
		t.Helper()
		entrySym.SetValue(value)
		switch kind {
		case 1:
			entrySym.SetType(0)
		case 2:
			entrySym.SetType(sym.STEXT)
		case 3:
			entrySym.SetType(sym.SDATA)
		}
		entryLoader.SetSymElfSym(entrySym.Sym(), global)
		entryLoader.SetSymLocalElfSym(entrySym.Sym(), local)
		elfIndex := ElfSymForReloc(ctxt, entrySym.Sym())
		*flagEntrySymbol, *FlagTextAddr, nerrors = entry, textAddress, 0
		ctxt.HeadType = objabi.Hlinux
		if aix == 1 {
			ctxt.HeadType = objabi.Haix
		}
		entryResult, panicked := entryGotValue(ctxt)
		entryStatus := 0
		if panicked {
			entryStatus = 3
		} else if nerrors == 1 {
			if kind == 0 {
				entryStatus = 1
			} else {
				entryStatus = 2
			}
		} else if nerrors != 0 {
			t.Fatal("unexpected entry error count")
		}
		for _, builder := range []*loader.SymbolBuilder{got, rel, rela, dynSym, dynStr} {
			builder.SetData(nil)
			builder.SetSize(0)
			builder.ResetRelocs()
		}
		ldr.SetSymDynid(imported.Sym(), -1)
		arch := sys.Arch386
		elf64 = wide == 1
		if elf64 {
			arch = sys.ArchAMD64
		}
		Nelfsym = counter
		got.SetData(bytes.Repeat([]byte{77}, length))
		got.SetSize(int64(length))
		ldr.SetGot(imported.Sym(), slot)
		if needs == 0 || slot >= 0 {
			ldr.SetSymDynid(imported.Sym(), dynID)
		}
		target := &Target{Arch: arch, HeadType: objabi.Hlinux, IsELF: true, LinkMode: LinkInternal}
		syms := &ArchSyms{GOT: got.Sym(), Rel: rel.Sym(), Rela: rela.Sym(), DynSym: dynSym.Sym(), DynStr: dynStr.Sym()}
		AddGotSym(target, ldr, syms, imported.Sym(), relocType)
		selected := rel.Sym()
		if elf64 {
			selected = rela.Sym()
		}
		relData := ldr.Data(selected)
		var info uint64
		var addend int64
		if len(relData) != 0 {
			rs := ldr.Relocs(selected)
			r := rs.At(0)
			if rs.Count() != 1 || r.Sym() != got.Sym() || r.Off() != 0 ||
				int(r.Siz()) != arch.PtrSize || r.Type() != objabi.R_ADDR {
				t.Fatal("GOT relocation did not reference the output slot")
			}
			addend = r.Add()
			if elf64 {
				info = binary.LittleEndian.Uint64(relData[8:])
				if binary.LittleEndian.Uint64(relData[16:]) != 0 {
					t.Fatal("unexpected ELF64 relocation addend bytes")
				}
			} else {
				info = uint64(binary.LittleEndian.Uint32(relData[4:]))
			}
		}
		gotData := ldr.Data(got.Sym())
		expect := bytes.Repeat([]byte{77}, length)
		if slot < 0 {
			expect = append(expect, make([]byte, arch.PtrSize)...)
		}
		if !bytes.Equal(gotData, expect) {
			t.Fatal("unexpected GOT data")
		}
		dynData, strData := ldr.Data(dynSym.Sym()), ldr.Data(dynStr.Sym())
		if slot < 0 && needs == 1 {
			expected := make([]byte, 16)
			expected[12] = 0x11
			if elf64 {
				expected = make([]byte, 24)
				expected[4] = 0x11
			}
			if !bytes.Equal(dynData, expected) || string(strData) != "import.fixture\x00" {
				t.Fatal("dynamic symbol registration wrote incorrect data")
			}
		}
		gotData, relData, dynData, strData = bytes.Clone(gotData), bytes.Clone(relData), bytes.Clone(dynData), bytes.Clone(strData)
		gotOffset, dynIndex, dynCount := ldr.SymGot(imported.Sym()), ldr.SymDynid(imported.Sym()), Nelfsym
		AddGotSym(target, ldr, syms, imported.Sym(), relocType)
		if gotOffset != ldr.SymGot(imported.Sym()) || dynIndex != ldr.SymDynid(imported.Sym()) || dynCount != Nelfsym {
			t.Fatal("duplicate GOT request changed indexes")
		}
		if !bytes.Equal(ldr.Data(got.Sym()), gotData) || !bytes.Equal(ldr.Data(selected), relData) ||
			!bytes.Equal(ldr.Data(dynSym.Sym()), dynData) || !bytes.Equal(ldr.Data(dynStr.Sym()), strData) {
			t.Fatal("duplicate GOT request changed metadata")
		}
		fmt.Fprintf(out, "%d %d %d %d %d %d %d %d %d %d %d %d %d", global, local, kind, value,
			textAddress, aix, wide, slot, length, relocType, dynID, needs, counter)
		for _, b := range []byte(entry) {
			fmt.Fprintf(out, " %d", b)
		}
		fmt.Fprintf(out, "\t%d|%d:%d|%d:%d:%d:%d:%d:%d:%d:%d:%d\n", elfIndex, entryStatus, entryResult,
			ldr.SymGot(imported.Sym()), len(gotData), len(relData), addend, info, ldr.SymDynid(imported.Sym()),
			Nelfsym, len(dynData), len(strData))
	}
	numeric := []string{"", "0", "012", "0xff", "0o71", "0b101", "1_000", "09", "1abc", "0x_",
		"9223372036854775807", "9223372036854775808", "0xffffffffffffffff"}
	for wide := range 2 {
		for needs := range 2 {
			for _, slot := range []int32{-1, 0, 24} {
				for _, token := range numeric {
					add(5, 0, 0, token, 13, 4096, 0, wide, slot, 8, 6, 3, needs, 7)
				}
				for kind := range 4 {
					for aix := range 2 {
						name := "ordinary.entry"
						if kind == 0 {
							name = "missing.entry"
						}
						add(5, 7, kind, name, 13, 4096, aix, wide, slot, 0, 6, 3, needs, 7)
					}
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			kind := random.IntN(4)
			entry := "ordinary.entry"
			if kind == 0 {
				entry = "missing.entry"
			}
			if random.IntN(2) == 0 {
				entry = fmt.Sprintf("0x%x", random.Uint64())
			}
			global, local := int32(random.IntN(1000)), int32(random.IntN(5))
			slot := int32(-1)
			if random.IntN(4) == 0 {
				slot = int32(8 * random.IntN(10))
			}
			add(global, local, kind, entry, int64(random.Uint64()), int64(random.Uint64()), random.IntN(2),
				random.IntN(2), slot, 8*random.IntN(5), uint32(6), int32(1+random.IntN(20)), random.IntN(2), 1+random.IntN(20))
		}
	}
	content, err := os.ReadFile(diag.Name())
	if err != nil || !strings.Contains(string(content), "missing entry symbol") || !strings.Contains(string(content), "ordinary.entry: entry not text") {
		t.Fatalf("entry diagnostics missing: %v", err)
	}
	if err := out.Flush(); err != nil {
		t.Fatal(err)
	}
}

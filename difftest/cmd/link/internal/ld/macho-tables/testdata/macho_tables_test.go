package ld

import (
	"bufio"
	"cmd/internal/sys"
	"cmd/link/internal/loader"
	"cmd/link/internal/sym"
	"encoding/binary"
	"fmt"
	"math/rand/v2"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func machoTablesWords[T ~uint8 | ~uint32](values []T) string {
	strs := make([]string, len(values))
	for i, value := range values {
		strs[i] = strconv.FormatUint(uint64(value), 10)
	}
	return "[" + strings.Join(strs, ",") + "]"
}

func TestGoLeanLinkerMachoTables(t *testing.T) {
	file, err := os.Create(os.Getenv("GOLEAN_LINKER_MACHO_TABLES"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	out := bufio.NewWriter(file)
	oldOrder, oldNext, oldKinds, oldLoad := sortsym, nsortsym, nkind, load
	defer func() { sortsym, nsortsym, nkind, load = oldOrder, oldNext, oldKinds, oldLoad }()
	sortsym, load = nil, nil
	ldr := loader.NewLoader(0, &loader.ErrorReporter{AfterErrorAction: func() { t.Fatal("missing symbol section") }})
	names := []string{"local·entry", "writable", "static", "dynamic", "imported", "host", "undefined"}
	kinds := []sym.SymKind{sym.STEXT, sym.SDATA, sym.STEXT, sym.STEXT, sym.SDYNIMPORT, sym.SHOSTOBJ, sym.SUNDEFEXT}
	table := ldr.CreateSymForUpdate(".machosymtab", 0)
	strtab := ldr.CreateSymForUpdate(".machosymstr", 0)
	plt := ldr.CreateSymForUpdate(".linkedit.plt", 0)
	got := ldr.CreateSymForUpdate(".linkedit.got", 0)
	carrier := ldr.CreateSymForUpdate("ordinary.carrier", 0)
	builders := make([]*loader.SymbolBuilder, len(names))
	symbols := make([]loader.Sym, len(names))
	ids := make(map[loader.Sym]int)
	for i, name := range names {
		b := ldr.CreateSymForUpdate(name, 0)
		b.SetType(kinds[i])
		builders[i], symbols[i], ids[b.Sym()] = b, b.Sym(), i
	}
	section := ldr.NewSection()
	outerSection := ldr.NewSection()
	outerSection.Extnum = 7
	ldr.SetSymSect(carrier.Sym(), outerSection)
	ldr.AddInteriorSym(carrier.Sym(), symbols[0])
	for _, s := range symbols[:4] {
		ldr.SetSymSect(s, section)
	}
	ldr.SetAttrCgoExportStatic(symbols[2], true)
	ldr.SetAttrCgoExportDynamic(symbols[3], true)
	ctxt := &Link{loader: ldr, Loaded: true, ArchSyms: ArchSyms{LinkEditPLT: plt.Sym(), LinkEditGOT: got.Sym()}}
	add := func(wide, dynamic, locals, exports, imports, base, pltSize, gotSize int, addr uint64, sec int) {
		t.Helper()
		arch := sys.Arch386
		if wide == 1 {
			arch = sys.ArchAMD64
		}
		ctxt.Arch, ctxt.canUsePlugins = arch, dynamic == 1
		section.Extnum = int16(sec)
		for i, b := range builders {
			b.SetValue(int64(addr + uint64(i)))
		}
		for _, b := range []*loader.SymbolBuilder{table, strtab} {
			b.SetData(nil)
			b.SetSize(0)
		}
		plt.SetSize(int64(pltSize))
		got.SetSize(int64(gotSize))
		load, sortsym = load[:0], sortsym[:0]
		sortsym = append(sortsym, symbols[:locals]...)
		sortsym = append(sortsym, symbols[2:2+exports]...)
		sortsym = append(sortsym, symbols[4:4+imports]...)
		nsortsym, nkind = len(sortsym), [NumSymKind]int{locals, exports, imports}
		machosymtab(ctxt)
		tab, str := ldr.Data(table.Sym()), ldr.Data(strtab.Sym())
		stride := 8 + arch.PtrSize
		if len(tab) != stride*nsortsym {
			t.Fatal("incorrect nlist record length")
		}
		haveString := 0
		for i, s := range sortsym {
			id := ids[s]
			record := tab[i*stride : (i+1)*stride]
			name := "_" + strings.ReplaceAll(names[id], "·", ".") + "\x00"
			index := int(binary.LittleEndian.Uint32(record[:4]))
			if index != haveString || string(str[index:index+len(name)]) != name {
				t.Fatal("incorrect Mach-O name table")
			}
			haveString += len(name)
			typ, sect, value := byte(14), byte(sec), addr+uint64(id)
			switch id {
			case 0:
				sect = 7
			case 1:
				if dynamic == 1 {
					typ = 15
				}
			case 2:
				typ = 31
			case 3:
				typ = 15
			default:
				typ, sect, value = 1, 0, 0
			}
			if record[4] != typ || record[5] != sect || record[6] != 0 || record[7] != 0 ||
				(arch.PtrSize == 4 && binary.LittleEndian.Uint32(record[8:]) != uint32(value)) ||
				(arch.PtrSize == 8 && binary.LittleEndian.Uint64(record[8:]) != value) {
				t.Fatalf("incorrect nlist fields for %q: %x", name, record)
			}
		}
		if haveString != len(str) {
			t.Fatal("unexpected trailing bytes in string table")
		}
		machodysymtab(ctxt, int64(base))
		if len(load) != 1 || len(load[0].data) != 18 {
			t.Fatal("incorrect dynamic symbol load command shape")
		}
		wantLoad := [18]uint32{0, uint32(locals), uint32(locals), uint32(exports), uint32(locals + exports), uint32(imports)}
		wantLoad[12], wantLoad[13] = uint32(base+len(tab)), uint32((pltSize+gotSize)/4)
		if load[0].type_ != 11 || !slices.Equal(load[0].data, wantLoad[:]) {
			t.Fatalf("incorrect dynamic symbol command: %+v", load[0])
		}
		fmt.Fprintf(out, "%d %d %d %d %d %d %d %d %d %d\t", wide, dynamic, locals, exports, imports,
			base, pltSize, gotSize, addr, sec)
		fmt.Fprintf(out, "%s|%s|%d:%s\n", machoTablesWords(tab), machoTablesWords(str), load[0].type_, machoTablesWords(load[0].data))
	}
	for wide := range 2 {
		for dynamic := range 2 {
			for locals := range 3 {
				for exports := range 3 {
					for imports := range 4 {
						add(wide, dynamic, locals, exports, imports, 256, 12, 16, 0x1234, 5)
					}
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			add(random.IntN(2), random.IntN(2), random.IntN(3), random.IntN(3), random.IntN(4),
				random.IntN(5000), 4*random.IntN(20), 4*random.IntN(20), uint64(random.Uint32()), 1+random.IntN(100))
		}
	}
	if err := out.Flush(); err != nil {
		t.Fatal(err)
	}
}

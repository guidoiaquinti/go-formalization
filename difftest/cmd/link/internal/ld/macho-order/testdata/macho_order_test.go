package ld

import (
	"bufio"
	"cmd/link/internal/loader"
	"cmd/link/internal/sym"
	"fmt"
	"internal/buildcfg"
	"math/rand/v2"
	"os"
	"strconv"
	"strings"
	"testing"
)

func machoOrderInts[T ~int32 | ~int](values []T) string {
	strs := make([]string, len(values))
	for i, value := range values {
		strs[i] = strconv.FormatInt(int64(value), 10)
	}
	return "[" + strings.Join(strs, ",") + "]"
}

func TestGoLeanLinkerMachoOrder(t *testing.T) {
	file, err := os.Create(os.Getenv("GOLEAN_LINKER_MACHO_ORDER"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	out := bufio.NewWriter(file)
	oldOrder, oldNext, oldKinds, oldSections := sortsym, nsortsym, nkind, Segtext.Sections
	oldStrip, oldPlugin, oldPlatform, oldArch := *FlagS, *flagPluginPath, machoPlatform, buildcfg.GOARCH
	defer func() {
		sortsym, nsortsym, nkind, Segtext.Sections = oldOrder, oldNext, oldKinds, oldSections
		*FlagS, *flagPluginPath, machoPlatform, buildcfg.GOARCH = oldStrip, oldPlugin, oldPlatform, oldArch
	}()
	sortsym = nil
	*flagPluginPath = "plugin/fixture"
	ldr := loader.NewLoader(0, &loader.ErrorReporter{})
	fixtures := []struct {
		name, ext string
		kind      sym.SymKind
	}{
		{"runtime.text", "runtime.text", sym.STEXT}, {"runtime.text.1", "runtime.text.1", sym.STEXT},
		{"runtime.text.3", "runtime.text.3", sym.STEXT}, {"runtime.etext", "runtime.etext", sym.STEXT},
		{"text.a", "zText", sym.STEXT}, {"text.b", "aText", sym.STEXT}, {"go:itab.Example", "go:itab.Example", sym.SRODATA},
		{"type:Thing", "type:Thing", sym.SRODATA}, {"type:.alg", "type:.alg", sym.SRODATA},
		{"go:link.pkghashExample", "go:link.pkghashExample", sym.SRODATA}, {".hidden", ".hidden", sym.SDATA},
		{"data.visible", "data.visible", sym.SDATA}, {"plugin.data", "plugin/fixture.marker", sym.SRODATA},
		{"dir.reader", "readdir_r", sym.SDYNIMPORT}, {"host.ref", "host.ref", sym.SHOSTOBJ},
		{"undefined.ref", "undefined.ref", sym.SUNDEFEXT}, {"tls.data", "tls.data", sym.STLSBSS},
	}
	symbols := make([]loader.Sym, len(fixtures))
	ids := make(map[loader.Sym]int)
	for i, f := range fixtures {
		b := ldr.CreateSymForUpdate(f.name, 0)
		b.SetType(f.kind)
		b.SetExtname(f.ext)
		symbols[i], ids[b.Sym()] = b.Sym(), i
	}
	ldr.InitReachable()
	ldr.SetSymDynimplib(symbols[13], "/usr/lib/libSystem.B.dylib")
	ctxt := &Link{loader: ldr, Loaded: true}
	add := func(strip, mode, mac, amd, sections int, reach, static, dynamic, local, hidden uint32, text []int) {
		t.Helper()
		*FlagS = strip == 1
		ctxt.BuildMode = []BuildMode{BuildModeExe, BuildModeShared, BuildModePlugin}[mode]
		machoPlatform = []MachoPlatform{PLATFORM_IOS, PLATFORM_MACOS, PLATFORM_MACCATALYST}[mac]
		buildcfg.GOARCH = "arm64"
		if amd == 1 {
			buildcfg.GOARCH = "amd64"
		}
		Segtext.Sections = make([]*sym.Section, sections)
		kinds, exports := make([]int, len(symbols)), make([]int, len(symbols))
		for i, s := range symbols {
			bit := uint32(1) << i
			ldr.SetAttrReachable(s, reach&bit != 0)
			ldr.SetAttrCgoExportStatic(s, static&bit != 0)
			ldr.SetAttrCgoExportDynamic(s, dynamic&bit != 0)
			ldr.SetAttrLocal(s, local&bit != 0)
			ldr.SetAttrNotInSymbolTable(s, hidden&bit != 0)
			ldr.SetSymDynid(s, -1)
			kinds[i] = symkind(ldr, s)
			if machoShouldExport(ctxt, ldr, s) {
				exports[i] = 1
			}
		}
		ctxt.Textp = ctxt.Textp[:0]
		for _, i := range text {
			ctxt.Textp = append(ctxt.Textp, symbols[i])
		}
		reset := func() {
			sortsym, nsortsym, nkind = sortsym[:0], 0, [NumSymKind]int{}
			ldr.SetSymExtname(symbols[13], "readdir_r")
		}
		order := func() []int {
			if nsortsym != len(sortsym) {
				t.Fatal("incorrect collected symbol count")
			}
			result := make([]int, len(sortsym))
			for i, s := range sortsym {
				result[i] = ids[s]
			}
			return result
		}
		reset()
		collectmachosyms(ctxt)
		collected, collectedCounts := order(), nkind
		renamed := 0
		if ldr.SymExtname(symbols[13]) == "readdir_r$INODE64" {
			renamed = 1
		}
		reset()
		machosymorder(ctxt)
		ordered := order()
		dynIDs := make([]int32, len(symbols))
		for i, s := range symbols {
			dynIDs[i] = ldr.SymDynid(s)
		}
		fmt.Fprintf(out, "%d %d %d %d %d %d %d %d %d %d", strip, mode, mac, amd, sections,
			reach, static, dynamic, local, hidden)
		for _, id := range text {
			fmt.Fprintf(out, " %d", id)
		}
		fmt.Fprintf(out, "\t%s|%s|%s:%s:%d|%s:%s:%s\n", machoOrderInts(kinds), machoOrderInts(exports),
			machoOrderInts(collected), machoOrderInts(collectedCounts[:]), renamed,
			machoOrderInts(ordered), machoOrderInts(dynIDs), machoOrderInts(nkind[:]))
	}
	for strip := range 2 {
		for mode := range 3 {
			for mac := range 3 {
				for amd := range 2 {
					for sections := 1; sections <= 4; sections++ {
						add(strip, mode, mac, amd, sections, 0x1ffff, 1<<4, 1<<5|1<<11, 0, 0, []int{4, 5, 4})
					}
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			text := make([]int, random.IntN(5))
			for i := range text {
				text[i] = 4 + random.IntN(2)
			}
			add(random.IntN(2), random.IntN(3), random.IntN(3), random.IntN(2), 1+random.IntN(4),
				random.Uint32(), random.Uint32(), random.Uint32(), random.Uint32(), random.Uint32(), text)
		}
	}
	if err := out.Flush(); err != nil {
		t.Fatal(err)
	}
}

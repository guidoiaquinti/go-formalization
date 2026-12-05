package elf

import (
	"bufio"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"strings"
	"testing"
)

func specification(value uint32, table []intName, prefix string) string {
	var consumed uint32
	var names []string
	for _, mask := range table {
		if value&mask.i == mask.i && consumed&mask.i == 0 {
			names = append(names, prefix+mask.s)
			consumed |= mask.i
		}
	}
	if residual := value &^ consumed; residual != 0 || len(names) == 0 {
		names = append(names, fmt.Sprintf("0x%x", residual))
	}
	return strings.Join(names, "+")
}

func TestGoLeanELFFlagEnums(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_ELF_FLAG_ENUMS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := bufio.NewWriter(f)
	custom := [][]intName{
		nil,
		{{4, "four"}, {1, "one"}, {2, "two"}},
		{{3, "pair"}, {1, "first"}, {3, "repeat"}, {12, "secondPair"}},
		{{0, "zero"}, {1, "one"}, {1, "repeat"}, {0, "lastZero"}},
	}
	emit := func(input, table int) {
		t.Helper()
		value := uint32(input)
		p, s, d, d1 := ProgFlag(value), SectionFlag(value), DynFlag(input), DynFlag1(value)
		actual := []string{p.String(), p.GoString(), s.String(), s.GoString(), d.String(), d.GoString(), d1.String(), d1.GoString(),
			flagName(value, custom[table], false), flagName(value, custom[table], true)}
		var expected []string
		for _, names := range [][]intName{progFlagExpected, sectionFlagExpected, dynFlagExpected, dynFlag1Expected, custom[table]} {
			expected = append(expected, specification(value, names, ""), specification(value, names, "elf."))
		}
		got, want := strings.Join(actual, "|"), strings.Join(expected, "|")
		if got != want {
			t.Fatalf("flags (%d,%d): Go returned %q, want %q", input, table, got, want)
		}
		fmt.Fprintf(rows, "%d %d|%s\n", input, table, want)
	}
	for i := range 4096 {
		emit(i, i%len(custom))
	}
	for i := range 32 {
		bit := uint32(1) << i
		emit(int(bit), i%len(custom))
		emit(int(^bit), (i+1)%len(custom))
	}
	for i, v := range []int{math.MinInt, math.MinInt + 1, -1, 0, 1, math.MaxInt - 1, math.MaxInt} {
		emit(v, i%len(custom))
	}
	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for i := range 17000 {
			emit(int(rng.Uint64()), i%len(custom))
		}
	}
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}

var progFlagExpected = []intName{
	{0x1, "PF_X"},
	{0x2, "PF_W"},
	{0x4, "PF_R"},
}

var sectionFlagExpected = []intName{
	{0x1, "SHF_WRITE"},
	{0x2, "SHF_ALLOC"},
	{0x4, "SHF_EXECINSTR"},
	{0x10, "SHF_MERGE"},
	{0x20, "SHF_STRINGS"},
	{0x40, "SHF_INFO_LINK"},
	{0x80, "SHF_LINK_ORDER"},
	{0x100, "SHF_OS_NONCONFORMING"},
	{0x200, "SHF_GROUP"},
	{0x400, "SHF_TLS"},
	{0x800, "SHF_COMPRESSED"},
}

var dynFlagExpected = []intName{
	{0x0001, "DF_ORIGIN"},
	{0x0002, "DF_SYMBOLIC"},
	{0x0004, "DF_TEXTREL"},
	{0x0008, "DF_BIND_NOW"},
	{0x0010, "DF_STATIC_TLS"},
}

var dynFlag1Expected = []intName{
	{0x00000001, "DF_1_NOW"},
	{0x00000002, "DF_1_GLOBAL"},
	{0x00000004, "DF_1_GROUP"},
	{0x00000008, "DF_1_NODELETE"},
	{0x00000010, "DF_1_LOADFLTR"},
	{0x00000020, "DF_1_INITFIRST"},
	{0x00000040, "DF_1_NOOPEN"},
	{0x00000080, "DF_1_ORIGIN"},
	{0x00000100, "DF_1_DIRECT"},
	{0x00000200, "DF_1_TRANS"},
	{0x00000400, "DF_1_INTERPOSE"},
	{0x00000800, "DF_1_NODEFLIB"},
	{0x00001000, "DF_1_NODUMP"},
	{0x00002000, "DF_1_CONFALT"},
	{0x00004000, "DF_1_ENDFILTEE"},
	{0x00008000, "DF_1_DISPRELDNE"},
	{0x00010000, "DF_1_DISPRELPND"},
	{0x00020000, "DF_1_NODIRECT"},
	{0x00040000, "DF_1_IGNMULDEF"},
	{0x00080000, "DF_1_NOKSYMS"},
	{0x00100000, "DF_1_NOHDR"},
	{0x00200000, "DF_1_EDITED"},
	{0x00400000, "DF_1_NORELOC"},
	{0x00800000, "DF_1_SYMINTPOSE"},
	{0x01000000, "DF_1_GLOBAUDIT"},
	{0x02000000, "DF_1_SINGLETON"},
	{0x04000000, "DF_1_STUB"},
	{0x08000000, "DF_1_PIE"},
	{0x10000000, "DF_1_KMOD"},
	{0x20000000, "DF_1_WEAKFILTER"},
	{0x40000000, "DF_1_NOCOMMON"},
}

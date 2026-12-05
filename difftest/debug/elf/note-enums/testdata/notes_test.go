package elf

import (
	"bufio"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"strconv"
	"strings"
	"testing"
)

func noteNameSpec(value uint32, table []intName, prefix string) string {
	var prior intName
	hasPrior := false
	for _, entry := range table {
		if entry.i == value {
			return prefix + entry.s
		}
		if entry.i < value {
			prior = entry
			hasPrior = true
		}
	}
	if hasPrior {
		return prefix + prior.s + "+" + strconv.FormatUint(uint64(value-prior.i), 10)
	}
	return strconv.FormatUint(uint64(value), 10)
}

func TestGoLeanELFNoteEnums(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_ELF_NOTE_ENUMS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := bufio.NewWriter(f)
	custom := [][]intName{
		nil,
		{{4, "four"}, {1, "one"}, {2, "two"}},
		{{3, "first"}, {3, "alias"}, {6, "six"}},
		{{7, "seven"}, {0, "zero"}, {0xffffffff, "upper"}},
	}
	emit := func(input, table int) {
		t.Helper()
		value := uint32(input)
		d, n := DynTag(input), NType(input)
		actual := []string{d.String(), d.GoString(), n.String(), n.GoString(),
			stringName(value, custom[table], false), stringName(value, custom[table], true)}
		var expected []string
		for _, names := range [][]intName{dynTagExpected, nTypeExpected, custom[table]} {
			expected = append(expected, noteNameSpec(value, names, ""), noteNameSpec(value, names, "elf."))
		}
		got, want := strings.Join(actual, "|"), strings.Join(expected, "|")
		if got != want {
			t.Fatalf("notes (%d,%d): Go returned %q, want %q", input, table, got, want)
		}
		fmt.Fprintf(rows, "%d %d|%s\n", input, table, want)
	}
	for i := range 1024 {
		emit(i, (i/8)%len(custom))
	}
	for _, table := range [][]intName{dynTagExpected, nTypeExpected} {
		for i, entry := range table {
			for _, offset := range []uint32{^uint32(0), 0, 1} {
				emit(int(entry.i+offset), i%len(custom))
			}
		}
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

var dynTagExpected = []intName{
	{0, "DT_NULL"},
	{1, "DT_NEEDED"},
	{2, "DT_PLTRELSZ"},
	{3, "DT_PLTGOT"},
	{4, "DT_HASH"},
	{5, "DT_STRTAB"},
	{6, "DT_SYMTAB"},
	{7, "DT_RELA"},
	{8, "DT_RELASZ"},
	{9, "DT_RELAENT"},
	{10, "DT_STRSZ"},
	{11, "DT_SYMENT"},
	{12, "DT_INIT"},
	{13, "DT_FINI"},
	{14, "DT_SONAME"},
	{15, "DT_RPATH"},
	{16, "DT_SYMBOLIC"},
	{17, "DT_REL"},
	{18, "DT_RELSZ"},
	{19, "DT_RELENT"},
	{20, "DT_PLTREL"},
	{21, "DT_DEBUG"},
	{22, "DT_TEXTREL"},
	{23, "DT_JMPREL"},
	{24, "DT_BIND_NOW"},
	{25, "DT_INIT_ARRAY"},
	{26, "DT_FINI_ARRAY"},
	{27, "DT_INIT_ARRAYSZ"},
	{28, "DT_FINI_ARRAYSZ"},
	{29, "DT_RUNPATH"},
	{30, "DT_FLAGS"},
	{32, "DT_ENCODING"},
	{32, "DT_PREINIT_ARRAY"},
	{33, "DT_PREINIT_ARRAYSZ"},
	{34, "DT_SYMTAB_SHNDX"},
	{0x6000000d, "DT_LOOS"},
	{0x6ffff000, "DT_HIOS"},
	{0x6ffffd00, "DT_VALRNGLO"},
	{0x6ffffdf5, "DT_GNU_PRELINKED"},
	{0x6ffffdf6, "DT_GNU_CONFLICTSZ"},
	{0x6ffffdf7, "DT_GNU_LIBLISTSZ"},
	{0x6ffffdf8, "DT_CHECKSUM"},
	{0x6ffffdf9, "DT_PLTPADSZ"},
	{0x6ffffdfa, "DT_MOVEENT"},
	{0x6ffffdfb, "DT_MOVESZ"},
	{0x6ffffdfc, "DT_FEATURE"},
	{0x6ffffdfd, "DT_POSFLAG_1"},
	{0x6ffffdfe, "DT_SYMINSZ"},
	{0x6ffffdff, "DT_SYMINENT"},
	{0x6ffffdff, "DT_VALRNGHI"},
	{0x6ffffe00, "DT_ADDRRNGLO"},
	{0x6ffffef5, "DT_GNU_HASH"},
	{0x6ffffef6, "DT_TLSDESC_PLT"},
	{0x6ffffef7, "DT_TLSDESC_GOT"},
	{0x6ffffef8, "DT_GNU_CONFLICT"},
	{0x6ffffef9, "DT_GNU_LIBLIST"},
	{0x6ffffefa, "DT_CONFIG"},
	{0x6ffffefb, "DT_DEPAUDIT"},
	{0x6ffffefc, "DT_AUDIT"},
	{0x6ffffefd, "DT_PLTPAD"},
	{0x6ffffefe, "DT_MOVETAB"},
	{0x6ffffeff, "DT_SYMINFO"},
	{0x6ffffeff, "DT_ADDRRNGHI"},
	{0x6ffffff0, "DT_VERSYM"},
	{0x6ffffff9, "DT_RELACOUNT"},
	{0x6ffffffa, "DT_RELCOUNT"},
	{0x6ffffffb, "DT_FLAGS_1"},
	{0x6ffffffc, "DT_VERDEF"},
	{0x6ffffffd, "DT_VERDEFNUM"},
	{0x6ffffffe, "DT_VERNEED"},
	{0x6fffffff, "DT_VERNEEDNUM"},
	{0x70000000, "DT_LOPROC"},
	{0x7ffffffd, "DT_AUXILIARY"},
	{0x7ffffffe, "DT_USED"},
	{0x7fffffff, "DT_FILTER"},
}

var nTypeExpected = []intName{
	{1, "NT_PRSTATUS"},
	{2, "NT_FPREGSET"},
	{3, "NT_PRPSINFO"},
}

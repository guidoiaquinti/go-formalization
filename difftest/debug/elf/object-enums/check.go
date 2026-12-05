package main

import (
	"debug/elf"
	"fmt"
	"log"
	"math"
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type enumName struct {
	value uint32
	name  string
}

func orderedName(names []enumName, value uint32) string {
	next, exact := slices.BinarySearchFunc(names, value, func(entry enumName, key uint32) int {
		if entry.value < key {
			return -1
		}
		if entry.value > key {
			return 1
		}
		return 0
	})
	if exact {
		return names[next].name
	}
	prior := names[next-1]
	return prior.name + "+" + strconv.FormatUint(uint64(value-prior.value), 10)
}

func machineName(value uint32) string {
	if name, ok := machineNames[value]; ok {
		return name
	}
	// Legacy entries form the tail of the pinned table and therefore take
	// fallback precedence over the ordered standard entries.
	switch {
	case value > 0x9026:
		return "EM_ALPHA+" + strconv.FormatUint(uint64(value-0x9026), 10)
	case value > 41:
		return "EM_ALPHA_STD+" + strconv.FormatUint(uint64(value-41), 10)
	case value > 10:
		return "EM_MIPS_RS4_BE+" + strconv.FormatUint(uint64(value-10), 10)
	default:
		return "EM_486+" + strconv.FormatUint(uint64(value-6), 10)
	}
}

func main() {
	var input strings.Builder
	var wants []string
	appendCase := func(group, value int, goMethods []string, left, right string) {
		want := strings.Join([]string{left, "elf." + left, right, "elf." + right}, "|")
		if strings.Join(goMethods, "|") != want {
			log.Fatalf("group %d value %d: Go returned %q, want %q", group, value, goMethods, want)
		}
		fmt.Fprintln(&input, group, value)
		wants = append(wants, want)
	}
	appendWide := func(value int) {
		p, s := elf.ProgType(value), elf.SectionType(uint32(value))
		appendCase(1, value, []string{p.String(), p.GoString(), s.String(), s.GoString()},
			orderedName(progTypeNames, uint32(value)), orderedName(sectionTypeNames, uint32(value)))
	}
	for i := range 1 << 16 {
		m, t := elf.Machine(i), elf.Type(i)
		appendCase(0, i, []string{m.String(), m.GoString(), t.String(), t.GoString()},
			machineName(uint32(i)), orderedName(objectTypeNames, uint32(i)))
		appendWide(i)
	}
	for _, table := range [][]enumName{progTypeNames, sectionTypeNames} {
		for _, entry := range table {
			for _, offset := range []uint32{^uint32(0), 0, 1} {
				appendWide(int(entry.value + offset))
			}
		}
	}
	for _, n := range []int{math.MinInt, math.MinInt + 1, -1, 0, 1, math.MaxInt - 1, math.MaxInt} {
		appendWide(n)
	}
	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for range 21000 {
			appendWide(int(rng.Uint64()))
		}
	}
	for i, got := range check.LeanRows("godiff-debug-elf-object-enums", len(wants), strings.NewReader(input.String())) {
		if got != wants[i] {
			log.Fatalf("row %d: Lean returned %q, want %q", i, got, wants[i])
		}
	}
	fmt.Printf("%d cases per Machine/Type method and %d per ProgType/SectionType method agreed in Go and Lean\n", 1<<16, len(wants)-(1<<16))
}

// Preserve the first spelling of aliases for the exact-name case.
var machineNames = map[uint32]string{
	0:      "EM_NONE",
	1:      "EM_M32",
	2:      "EM_SPARC",
	3:      "EM_386",
	4:      "EM_68K",
	5:      "EM_88K",
	7:      "EM_860",
	8:      "EM_MIPS",
	9:      "EM_S370",
	10:     "EM_MIPS_RS3_LE",
	15:     "EM_PARISC",
	17:     "EM_VPP500",
	18:     "EM_SPARC32PLUS",
	19:     "EM_960",
	20:     "EM_PPC",
	21:     "EM_PPC64",
	22:     "EM_S390",
	36:     "EM_V800",
	37:     "EM_FR20",
	38:     "EM_RH32",
	39:     "EM_RCE",
	40:     "EM_ARM",
	42:     "EM_SH",
	43:     "EM_SPARCV9",
	44:     "EM_TRICORE",
	45:     "EM_ARC",
	46:     "EM_H8_300",
	47:     "EM_H8_300H",
	48:     "EM_H8S",
	49:     "EM_H8_500",
	50:     "EM_IA_64",
	51:     "EM_MIPS_X",
	52:     "EM_COLDFIRE",
	53:     "EM_68HC12",
	54:     "EM_MMA",
	55:     "EM_PCP",
	56:     "EM_NCPU",
	57:     "EM_NDR1",
	58:     "EM_STARCORE",
	59:     "EM_ME16",
	60:     "EM_ST100",
	61:     "EM_TINYJ",
	62:     "EM_X86_64",
	63:     "EM_PDSP",
	64:     "EM_PDP10",
	65:     "EM_PDP11",
	66:     "EM_FX66",
	67:     "EM_ST9PLUS",
	68:     "EM_ST7",
	69:     "EM_68HC16",
	70:     "EM_68HC11",
	71:     "EM_68HC08",
	72:     "EM_68HC05",
	73:     "EM_SVX",
	74:     "EM_ST19",
	75:     "EM_VAX",
	76:     "EM_CRIS",
	77:     "EM_JAVELIN",
	78:     "EM_FIREPATH",
	79:     "EM_ZSP",
	80:     "EM_MMIX",
	81:     "EM_HUANY",
	82:     "EM_PRISM",
	83:     "EM_AVR",
	84:     "EM_FR30",
	85:     "EM_D10V",
	86:     "EM_D30V",
	87:     "EM_V850",
	88:     "EM_M32R",
	89:     "EM_MN10300",
	90:     "EM_MN10200",
	91:     "EM_PJ",
	92:     "EM_OPENRISC",
	93:     "EM_ARC_COMPACT",
	94:     "EM_XTENSA",
	95:     "EM_VIDEOCORE",
	96:     "EM_TMM_GPP",
	97:     "EM_NS32K",
	98:     "EM_TPC",
	99:     "EM_SNP1K",
	100:    "EM_ST200",
	101:    "EM_IP2K",
	102:    "EM_MAX",
	103:    "EM_CR",
	104:    "EM_F2MC16",
	105:    "EM_MSP430",
	106:    "EM_BLACKFIN",
	107:    "EM_SE_C33",
	108:    "EM_SEP",
	109:    "EM_ARCA",
	110:    "EM_UNICORE",
	111:    "EM_EXCESS",
	112:    "EM_DXP",
	113:    "EM_ALTERA_NIOS2",
	114:    "EM_CRX",
	115:    "EM_XGATE",
	116:    "EM_C166",
	117:    "EM_M16C",
	118:    "EM_DSPIC30F",
	119:    "EM_CE",
	120:    "EM_M32C",
	131:    "EM_TSK3000",
	132:    "EM_RS08",
	133:    "EM_SHARC",
	134:    "EM_ECOG2",
	135:    "EM_SCORE7",
	136:    "EM_DSP24",
	137:    "EM_VIDEOCORE3",
	138:    "EM_LATTICEMICO32",
	139:    "EM_SE_C17",
	140:    "EM_TI_C6000",
	141:    "EM_TI_C2000",
	142:    "EM_TI_C5500",
	143:    "EM_TI_ARP32",
	144:    "EM_TI_PRU",
	160:    "EM_MMDSP_PLUS",
	161:    "EM_CYPRESS_M8C",
	162:    "EM_R32C",
	163:    "EM_TRIMEDIA",
	164:    "EM_QDSP6",
	165:    "EM_8051",
	166:    "EM_STXP7X",
	167:    "EM_NDS32",
	168:    "EM_ECOG1",
	169:    "EM_MAXQ30",
	170:    "EM_XIMO16",
	171:    "EM_MANIK",
	172:    "EM_CRAYNV2",
	173:    "EM_RX",
	174:    "EM_METAG",
	175:    "EM_MCST_ELBRUS",
	176:    "EM_ECOG16",
	177:    "EM_CR16",
	178:    "EM_ETPU",
	179:    "EM_SLE9X",
	180:    "EM_L10M",
	181:    "EM_K10M",
	183:    "EM_AARCH64",
	185:    "EM_AVR32",
	186:    "EM_STM8",
	187:    "EM_TILE64",
	188:    "EM_TILEPRO",
	189:    "EM_MICROBLAZE",
	190:    "EM_CUDA",
	191:    "EM_TILEGX",
	192:    "EM_CLOUDSHIELD",
	193:    "EM_COREA_1ST",
	194:    "EM_COREA_2ND",
	195:    "EM_ARC_COMPACT2",
	196:    "EM_OPEN8",
	197:    "EM_RL78",
	198:    "EM_VIDEOCORE5",
	199:    "EM_78KOR",
	200:    "EM_56800EX",
	201:    "EM_BA1",
	202:    "EM_BA2",
	203:    "EM_XCORE",
	204:    "EM_MCHP_PIC",
	205:    "EM_INTEL205",
	206:    "EM_INTEL206",
	207:    "EM_INTEL207",
	208:    "EM_INTEL208",
	209:    "EM_INTEL209",
	210:    "EM_KM32",
	211:    "EM_KMX32",
	212:    "EM_KMX16",
	213:    "EM_KMX8",
	214:    "EM_KVARC",
	215:    "EM_CDP",
	216:    "EM_COGE",
	217:    "EM_COOL",
	218:    "EM_NORC",
	219:    "EM_CSR_KALIMBA ",
	220:    "EM_Z80 ",
	221:    "EM_VISIUM ",
	222:    "EM_FT32 ",
	223:    "EM_MOXIE",
	224:    "EM_AMDGPU",
	243:    "EM_RISCV",
	244:    "EM_LANAI",
	247:    "EM_BPF",
	258:    "EM_LOONGARCH",
	6:      "EM_486",
	41:     "EM_ALPHA_STD",
	0x9026: "EM_ALPHA",
}

var progTypeNames = []enumName{
	{0, "PT_NULL"},
	{1, "PT_LOAD"},
	{2, "PT_DYNAMIC"},
	{3, "PT_INTERP"},
	{4, "PT_NOTE"},
	{5, "PT_SHLIB"},
	{6, "PT_PHDR"},
	{7, "PT_TLS"},
	{0x60000000, "PT_LOOS"},
	{0x6474e550, "PT_GNU_EH_FRAME"},
	{0x6474e551, "PT_GNU_STACK"},
	{0x6474e552, "PT_GNU_RELRO"},
	{0x6474e553, "PT_GNU_PROPERTY"},
	{0x65041580, "PT_PAX_FLAGS"},
	{0x65a3dbe6, "PT_OPENBSD_RANDOMIZE"},
	{0x65a3dbe7, "PT_OPENBSD_WXNEEDED"},
	{0x65a41be6, "PT_OPENBSD_BOOTDATA"},
	{0x6ffffffb, "PT_SUNWSTACK"},
	{0x6fffffff, "PT_HIOS"},
	{0x70000000, "PT_LOPROC"},
	{0x7fffffff, "PT_HIPROC"},
}

var sectionTypeNames = []enumName{
	{0, "SHT_NULL"},
	{1, "SHT_PROGBITS"},
	{2, "SHT_SYMTAB"},
	{3, "SHT_STRTAB"},
	{4, "SHT_RELA"},
	{5, "SHT_HASH"},
	{6, "SHT_DYNAMIC"},
	{7, "SHT_NOTE"},
	{8, "SHT_NOBITS"},
	{9, "SHT_REL"},
	{10, "SHT_SHLIB"},
	{11, "SHT_DYNSYM"},
	{14, "SHT_INIT_ARRAY"},
	{15, "SHT_FINI_ARRAY"},
	{16, "SHT_PREINIT_ARRAY"},
	{17, "SHT_GROUP"},
	{18, "SHT_SYMTAB_SHNDX"},
	{0x60000000, "SHT_LOOS"},
	{0x6ffffff5, "SHT_GNU_ATTRIBUTES"},
	{0x6ffffff6, "SHT_GNU_HASH"},
	{0x6ffffff7, "SHT_GNU_LIBLIST"},
	{0x6ffffffd, "SHT_GNU_VERDEF"},
	{0x6ffffffe, "SHT_GNU_VERNEED"},
	{0x6fffffff, "SHT_GNU_VERSYM"},
	{0x70000000, "SHT_LOPROC"},
	{0x7000002a, "SHT_MIPS_ABIFLAGS"},
	{0x7fffffff, "SHT_HIPROC"},
	{0x80000000, "SHT_LOUSER"},
	{0xffffffff, "SHT_HIUSER"},
}

var objectTypeNames = []enumName{
	{0, "ET_NONE"},
	{1, "ET_REL"},
	{2, "ET_EXEC"},
	{3, "ET_DYN"},
	{4, "ET_CORE"},
	{0xfe00, "ET_LOOS"},
	{0xfeff, "ET_HIOS"},
	{0xff00, "ET_LOPROC"},
	{0xffff, "ET_HIPROC"},
}

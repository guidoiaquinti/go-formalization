package main

import (
	"debug/elf"
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

var classes = map[int]string{0: "ELFCLASSNONE", 1: "ELFCLASS32", 2: "ELFCLASS64"}
var dataFormats = map[int]string{0: "ELFDATANONE", 1: "ELFDATA2LSB", 2: "ELFDATA2MSB"}
var versions = map[int]string{0: "EV_NONE", 1: "EV_CURRENT"}
var osabis = map[int]string{
	0: "NONE", 1: "HPUX", 2: "NETBSD", 3: "LINUX", 4: "HURD", 5: "86OPEN", 6: "SOLARIS",
	7: "AIX", 8: "IRIX", 9: "FREEBSD", 10: "TRU64", 11: "MODESTO", 12: "OPENBSD", 13: "OPENVMS",
	14: "NSK", 15: "AROS", 16: "FENIXOS", 17: "CLOUDABI", 97: "ARM", 255: "STANDALONE",
}

func expected(names map[int]string, prefix string) [256]string {
	var out [256]string
	name := ""
	previous := 0
	for value := range out {
		if next, found := names[value]; found {
			name = prefix + next
			previous = value
		}
		out[value] = name
		if value != previous {
			out[value] += fmt.Sprintf("+%d", value-previous)
		}
	}
	return out
}

func main() {
	classNames := expected(classes, "")
	dataNames := expected(dataFormats, "")
	osabiNames := expected(osabis, "ELFOSABI_")
	versionNames := expected(versions, "")
	var input strings.Builder
	wants := make([]string, 256)
	for i := range wants {
		c, d, a, v := elf.Class(i), elf.Data(i), elf.OSABI(i), elf.Version(i)
		got := []string{c.String(), c.GoString(), d.String(), d.GoString(), a.String(), a.GoString(), v.String(), v.GoString()}
		want := []string{classNames[i], "elf." + classNames[i], dataNames[i], "elf." + dataNames[i],
			osabiNames[i], "elf." + osabiNames[i], versionNames[i], "elf." + versionNames[i]}
		wants[i] = strings.Join(want, "|")
		if strings.Join(got, "|") != wants[i] {
			log.Fatalf("byte %d: Go returned %q, want %q", i, got, want)
		}
		fmt.Fprintln(&input, i)
	}
	for i, got := range check.LeanRows("godiff-debug-elf-header-enums", len(wants), strings.NewReader(input.String())) {
		if got != wants[i] {
			log.Fatalf("byte %d: Lean returned %q, want %q", i, got, wants[i])
		}
	}
	fmt.Printf("all %d byte values agreed for each of the eight ELF enum formatting methods\n", len(wants))
}

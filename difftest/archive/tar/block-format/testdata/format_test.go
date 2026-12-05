package tar

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
)

func goLeanBlock(seed, kind int) block {
	var header block
	for i := range 8 {
		header[i] = byte('a' + seed%26)
		seed /= 26
	}
	copy(header[8:10], "é")
	copy(header[100:108], "0000644\x00")
	copy(header[108:116], "0000000\x00")
	copy(header[116:124], "0000000\x00")
	copy(header[124:136], "00000000000\x00")
	copy(header[136:148], "00000000000\x00")
	header[156] = '0'
	switch kind {
	case 1:
		copy(header[257:265], "ustar  \x00")
	case 2:
		copy(header[257:265], "ustar\x0000")
	case 3:
		copy(header[257:265], "ustar\x0000")
		copy(header[508:], "tar\x00")
	case 4:
		copy(header[257:265], "ustar 00")
	}
	return header
}

func goLeanChecksum(header *block, signed bool) int {
	result := 8 * int(' ')
	for i, b := range header {
		if i >= 148 && i < 156 {
			continue
		}
		if signed && b >= 128 {
			result += int(b) - 256
		} else {
			result += int(b)
		}
	}
	return result
}

func goLeanRender(header *block) string {
	var result []string
	for _, part := range [][]byte{header[148:156], header[257:265], header[508:]} {
		for _, b := range part {
			result = append(result, strconv.Itoa(int(b)))
		}
	}
	return strings.Join(result, ",")
}

func goLeanFormatClass(header *block) int {
	switch magic := string(header[257:263]); magic {
	case "ustar\x00":
		if string(header[508:]) == "tar\x00" {
			return 16
		}
		return 6
	case "ustar ":
		if string(header[263:265]) == " \x00" {
			return 8
		}
	}
	return 1
}

func TestGoLeanBlockFormat(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_TAR_FORMAT_INPUT"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	output, err := os.Create(os.Getenv("GOLEAN_TAR_FORMAT_OUTPUT"))
	if err != nil {
		t.Fatal(err)
	}
	defer output.Close()
	writer := bufio.NewWriter(output)
	scanner := bufio.NewScanner(file)
	profiles := 0
	for scanner.Scan() {
		profiles++
		var width, seed, kind, checksum, flags int
		if _, err := fmt.Sscan(scanner.Text(), &width, &seed, &kind, &checksum, &flags); err != nil {
			t.Fatal(err)
		}
		header := goLeanBlock(seed, kind)
		value := goLeanChecksum(&header, checksum == 0)
		if checksum == 2 {
			value++
		}
		copy(header[148:156], fmt.Sprintf("%06o\x00 ", value))
		initial := header.getFormat()
		wantInitial := goLeanFormatClass(&header)
		if checksum == 2 {
			wantInitial = 0
		}
		if int(initial) != wantInitial {
			t.Fatalf("profile %d: initial format %d, want %d", profiles, initial, wantInitial)
		}

		want := header
		switch {
		case flags&1 != 0:
		case flags&8 != 0:
			copy(want[257:265], "ustar  \x00")
		case flags&16 != 0:
			copy(want[257:265], "ustar\x0000")
			copy(want[508:], "tar\x00")
		default:
			copy(want[257:265], "ustar\x0000")
		}
		copy(want[148:156], fmt.Sprintf("%06o\x00 ", goLeanChecksum(&want, false)))
		header.setFormat(Format(flags))
		if header != want {
			t.Fatalf("profile %d: stamped bytes %s, want %s or unrelated bytes changed", profiles,
				goLeanRender(&header), goLeanRender(&want))
		}
		updated := header.getFormat()
		if expected := goLeanFormatClass(&want); int(updated) != expected {
			t.Fatalf("profile %d: updated format %d, want %d", profiles, updated, expected)
		}
		if _, err := fmt.Fprintf(writer, "%d | %d | %s\n", initial, updated, goLeanRender(&header)); err != nil {
			t.Fatal(err)
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
	if profiles != 50865 {
		t.Fatalf("read %d profiles, want 50865", profiles)
	}
	if err := writer.Flush(); err != nil {
		t.Fatal(err)
	}
}

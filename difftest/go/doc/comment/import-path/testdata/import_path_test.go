package comment

import (
	"bufio"
	"fmt"
	"math/rand/v2"
	"os"
	"strconv"
	"strings"
	"testing"
)

const allowedImportBytes = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-.~_+"
const elementBody = "AaZz09-.~_+"

func importByteReference(b byte) bool {
	return strings.IndexByte(allowedImportBytes, b) >= 0
}

func importElemReference(s string) bool {
	return s != "" && s[0] != '.' && s[len(s)-1] != '.' &&
		strings.Trim(s, allowedImportBytes) == ""
}

func importPathReference(s string) bool {
	if strings.HasPrefix(s, "-") {
		return false
	}
	for part := range strings.SplitSeq(s, "/") {
		if !importElemReference(part) {
			return false
		}
	}
	return true
}

func TestGoLeanImportPath(t *testing.T) {
	file, err := os.Create(os.Getenv("GOLEAN_DOC_COMMENT_IMPORT_PATH_ROWS"))
	if err != nil {
		t.Fatal(err)
	}
	out := bufio.NewWriter(file)
	emit := func(b byte, path string) {
		t.Helper()
		ok := importByteReference(b)
		elem := importElemReference(path)
		full := importPathReference(path)
		if got := importPathOK(b); got != ok {
			t.Fatalf("importPathOK(%#02x) = %t, want %t", b, got, ok)
		}
		if got := validImportPathElem(path); got != elem {
			t.Fatalf("validImportPathElem(%q) = %t, want %t", path, got, elem)
		}
		if got := validImportPath(path); got != full {
			t.Fatalf("validImportPath(%q) = %t, want %t", path, got, full)
		}
		fmt.Fprintf(out, "%d %d", strconv.IntSize, b)
		for i := range len(path) {
			fmt.Fprintf(out, " %d", path[i])
		}
		fmt.Fprintf(out, "|%t %t %t\n", ok, elem, full)
	}
	for i := range 256 {
		emit(byte(i), string([]byte{byte(i)}))
	}
	fixed := []string{
		"", ".", "..", ".a", "a.", "a..b", "-", "-a",
		"/", "a/", "/a", "//", "a//b", "a///b", "a/-b", "a/-",
		"a/.b", "a/b.", "a/+b", "a/~/b", "a/_", "go/doc/comment", "a/é", "a/\xff",
	}
	for i, path := range fixed {
		emit(byte(i), path)
	}
	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		part := func() string {
			b := make([]byte, rng.IntN(32)+1)
			for i := range b {
				b[i] = elementBody[rng.IntN(len(elementBody))]
			}
			b[0], b[len(b)-1] = 'a', 'Z'
			return string(b)
		}
		for i := range 17_000 {
			first, second := part(), part()
			path := first
			switch i % 12 {
			case 1:
				path = first + "/" + second
			case 2:
				path = first + "/-" + second
			case 3:
				path = first + "//" + second
			case 4:
				path = first + "/"
			case 5:
				path = "/" + second
			case 6:
				path = "-" + first + "/" + second
			case 7:
				path = first + "/." + second
			case 8:
				path = first + "/" + second + "."
			case 9:
				path = first + string([]byte{byte(rng.Uint32())}) + second
			case 10:
				path = first + "/" + second + "/日本語"
			case 11:
				raw := make([]byte, rng.IntN(12))
				for j := range raw {
					raw[j] = byte(rng.Uint32())
				}
				path = string(raw)
			}
			emit(byte(rng.Uint32()), path)
		}
	}
	if err := out.Flush(); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
}

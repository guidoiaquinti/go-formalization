package main

import (
	"fmt"
	"log"
	"math/big"
	"math/rand/v2"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"unicode"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func leaf(input string) string {
	if input == "" {
		return "."
	}
	input = strings.TrimRight(input, "/")
	if input == "" {
		return "/"
	}
	return input[strings.LastIndexByte(input, '/')+1:]
}

func version(input string) bool {
	if !strings.HasPrefix(input, "v") {
		return false
	}
	n, ok := new(big.Int).SetString(input[1:], 10)
	if !ok || !n.IsInt64() {
		return false
	}
	return int64(int(n.Int64())) == n.Int64()
}

func want(input string) string {
	name := leaf(input)
	if version(name) {
		dir, _ := path.Split(input)
		if parent := path.Clean(dir); parent != "." {
			name = leaf(parent)
		}
	}
	name = strings.TrimPrefix(name, "go-")
	for i, r := range name {
		if r != '_' && !unicode.In(r, unicode.L, unicode.Nd) {
			return name[:i]
		}
	}
	return name
}

func cases() []string {
	result := []string{
		"", "/", "///", ".", "..", "go-", "go-go-doc", "go-é١_!",
		"pkg/foo", "pkg/go-foo", "pkg/go-foo/v2", "pkg/go-foo/v+2",
		"pkg/go-foo/v-2", "pkg/go-foo/v02", "pkg/go-foo/v", "pkg/go-foo/v1_2",
		"pkg/go-foo/v2147483648", "pkg/go-foo/v9223372036854775807",
		"pkg/go-foo/v9223372036854775808", "pkg/go-foo/v-9223372036854775808",
		"pkg/go-foo/v-9223372036854775809", "pkg/go-foo/v2/", "v2", "./v2", "/v2",
		"pkg/a/../v2", "pkg/a/./v2", "foo..bar", "a\x00b", "a\xffb", "a�b",
		"名٢_𐐀", "e\u0301", "xⅣ", "x²", "x٢",
	}
	for value := range 256 {
		result = append(result, "pkg/go-a"+string([]byte{byte(value)})+"_end")
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			raw := make([]byte, random.IntN(33))
			for i := range raw {
				raw[i] = byte(random.Uint32())
			}
			identifier := string([]rune{'A', '名', '٢', '_', '𐐀'}[random.IntN(5)])
			switch random.IntN(4) {
			case 0:
				result = append(result, string(raw))
			case 1:
				result = append(result, "pkg/go-"+identifier+string(raw))
			case 2:
				result = append(result, string(raw)+"/go-"+identifier+"/v"+strconv.FormatInt(int64(random.Uint64()), 10))
			case 3:
				separator := []string{"/", "/./", "//", "/../"}[random.IntN(4)]
				result = append(result, identifier+separator+"v"+string(raw)+"/")
			}
		}
	}
	return result
}

func compare() error {
	allCases := cases()
	var input, withExpected strings.Builder
	expected := make([]string, len(allCases))
	for i, c := range allCases {
		want := want(c)
		fmt.Fprintf(&withExpected, "x%x x%x\n", c, want)
		fmt.Fprint(&input, strconv.IntSize)
		for j := range len(c) {
			fmt.Fprintf(&input, " %d", c[j])
		}
		input.WriteByte('\n')
		var row strings.Builder
		row.WriteString("bytes")
		for j := range len(want) {
			fmt.Fprintf(&row, " %d", want[j])
		}
		expected[i] = row.String()
	}
	tmp, err := os.MkdirTemp("", "golean-doc-assumed-name-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	profiles := filepath.Join(tmp, "profiles")
	if err := os.WriteFile(profiles, []byte(withExpected.String()), 0600); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_DOC_ASSUMED_NAME", profiles); err != nil {
		return err
	}
	defer os.Unsetenv("GOLEAN_DOC_ASSUMED_NAME")
	const fixture = "difftest/go/doc/assumed-package-name/testdata/assumed_package_name_test.go"
	if err := check.TestInPackage("go/doc", "TestGoLeanAssumedPackageName", fixture); err != nil {
		return err
	}
	for i, got := range check.LeanRows("godiff-doc-assumed-package-name", len(allCases), strings.NewReader(input.String())) {
		if got != expected[i] {
			return fmt.Errorf("case %q: Lean returned %q, want %q", allCases[i], got, expected[i])
		}
	}
	fmt.Printf("go/doc.assumedPackageName matched %d boundaries and 60,000 samples at native %d-bit int\n", len(allCases)-60000, strconv.IntSize)
	return nil
}

func main() {
	if err := compare(); err != nil {
		log.Fatal(err)
	}
}

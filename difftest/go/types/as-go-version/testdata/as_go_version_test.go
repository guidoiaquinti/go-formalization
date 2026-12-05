package types

import (
	"bufio"
	"fmt"
	"math/rand/v2"
	"os"
	"regexp"
	"strings"
	"testing"
)

func TestGoLeanTypesAsGoVersion(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_TYPES_AS_GO_VERSION"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := bufio.NewWriter(f)
	// Captures the language version components, without depending on go/version.
	pattern := regexp.MustCompile(`^go(0|[1-9][0-9]*)(?:\.(0|[1-9][0-9]*)(?:(?:\.(?:0|[1-9][0-9]*))|(?:[a-z]+(?:0|[1-9][0-9]*)?))?)?$`)
	add := func(input string) {
		t.Helper()
		stem, _, _ := strings.Cut(input, "-")
		parts := pattern.FindStringSubmatch(stem)
		want := ""
		if parts != nil {
			major, minor := parts[1], parts[2]
			if minor == "" {
				minor = "0"
			}
			want = "go" + major
			if major != "1" || minor != "0" {
				want += "." + minor
			}
		}
		if got := asGoVersion(input); string(got) != want {
			t.Fatalf("asGoVersion(%q) = %q, want %q", input, got, want)
		}
		fmt.Fprintf(rows, "%d", len(input))
		for i := range len(input) {
			fmt.Fprintf(rows, " %d", input[i])
		}
		fmt.Fprintf(rows, "|lang:%s\n", want)
	}
	prefixes := []string{"go", "", "Go", "gox", " go"}
	majors := []string{"", "0", "1", "2", "01", "9999999999999999999999999999"}
	endings := []string{"", ".0", ".20.1", ".21", ".27rc2", ".27preview", ".2z0",
		".2.0rc1", ".02", ".2rc01", ".2RC", ".2\x00", ".2.2147483648", ".2."}
	extensions := []string{"", "-", "-custom", "-\x00\xff"}
	for _, prefix := range prefixes {
		for _, major := range majors {
			for _, ending := range endings {
				for _, extension := range extensions {
					add(prefix + major + ending + extension)
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for i := range 20000 {
			switch i % 4 {
			case 0:
				add(fmt.Sprintf("go%d.%d.%d", random.Uint64(), random.Uint64(), random.Uint64()))
			case 1:
				add(fmt.Sprintf("go1.%dpreview%d-custom", random.Uint64(), random.Uint64()))
			case 2:
				stem := []byte(fmt.Sprintf("go1.%drc%d", random.IntN(100), random.IntN(100)))
				stem[random.IntN(len(stem))] = byte(random.Uint64())
				add(string(stem))
			case 3:
				bytes := make([]byte, random.IntN(41))
				for j := range bytes {
					bytes[j] = byte(random.Uint64())
				}
				add(string(bytes))
			}
		}
	}
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}

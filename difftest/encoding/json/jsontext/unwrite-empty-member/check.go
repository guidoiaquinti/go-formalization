package main

import (
	"bytes"
	"encoding/gob"
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Quoted, Value, Before, After              string
	Multi, Duplicate, Prior, Restore, Removed bool
}

func octets(s string) string {
	parts := make([]string, len(s))
	for i, b := range []byte(s) {
		parts[i] = strconv.Itoa(int(b))
	}
	return strings.Join(parts, ",")
}

func boolNum(value bool) int {
	if value {
		return 1
	}
	return 0
}

func run() error {
	const object = uint64(1) << 63
	var rows []fixture
	var want []string
	var wire bytes.Buffer
	values := []string{"null", `""`, "{}", "[]", `"\""`, `"text"`, "false", "0", "true", "-12"}
	add := func(quoted string, mode int) {
		value := values[mode%len(values)]
		flags := mode / len(values)
		multi, duplicate, prior := flags&1 != 0, flags&2 != 0, flags&4 != 0
		restore := prior && flags&8 != 0
		prefix, sep, colon := "{", "", ":"
		if multi {
			sep, colon = "\n  ", ": "
		}
		length := uint64(2)
		if prior {
			prefix += sep + `"prior"` + colon + "1"
			length += 2
		}
		before := prefix
		if prior {
			before += ","
		}
		before += sep + quoted + colon + value
		removed := mode%len(values) < 4
		after := before
		final := length
		if removed {
			after = prefix
			final -= 2
		}
		rows = append(rows, fixture{quoted, value, before, after, multi, duplicate, prior, restore, removed})
		fmt.Fprint(&wire, object|length, " ", boolNum(duplicate), " ", boolNum(restore))
		for _, b := range []byte(before) {
			fmt.Fprint(&wire, " ", b)
		}
		fmt.Fprintln(&wire)
		want = append(want, fmt.Sprintf("%t %d %t %t|%s", removed, object|final, removed && !duplicate, removed && restore, octets(after)))
	}
	for mode := range 160 {
		add(`"\u0061"`, mode)
	}
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		alphabet := []rune{'z', '\x00', '\r', '\t', ' ', '"', '\\', '<', '&', 'é', '😀'}
		for range 20_000 {
			var name strings.Builder
			for range rng.Intn(10) {
				name.WriteRune(alphabet[rng.Intn(len(alphabet))])
			}
			quoted, _ := json.Marshal(name.String())
			add(string(quoted), rng.Intn(160))
		}
	}
	for _, last := range []uint64{0, 1, object, object | 1} {
		fmt.Fprintln(&wire, last, 0, 0, 123)
		want = append(want, "BUG: must be called on an object after writing a value")
	}
	for i, got := range check.LeanRows("godiff-jsontext-unwrite-empty-member", len(want), &wire) {
		if got != want[i] {
			return fmt.Errorf("row %d: Lean %q, expected %q", i, got, want[i])
		}
	}
	f, err := os.CreateTemp("", "golean-unwrite-name-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	err = gob.NewEncoder(f).Encode(rows)
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	if err := os.Setenv("GOLEAN_UNWRITE_MEMBER", f.Name()); err != nil {
		return err
	}
	return check.TestInPackage("encoding/json/jsontext", "TestGoLeanUnwriteEmptyMember", "difftest/encoding/json/jsontext/unwrite-empty-member/testdata/unwrite_test.go")
}
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

package main

import (
	"bytes"
	"encoding/gob"
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"os"
	"slices"
	"strconv"
	"strings"
	"unicode/utf16"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	XName, XBuffer, YName, YBuffer string
	Want                           int
}

func compareText(x, y string) int {
	return slices.Compare(utf16.Encode([]rune(x)), utf16.Encode([]rune(y)))
}

func run() error {
	var rows []fixture
	var input bytes.Buffer
	add := func(x, xb, y, yb string) {
		want := compareText(x, y)
		if want == 0 {
			want = compareText(strings.TrimLeft(xb, ", \n\r\t"), strings.TrimLeft(yb, ", \n\r\t"))
		}
		rows = append(rows, fixture{x, xb, y, yb, want})
		fmt.Fprint(&input, len(x), " ", len(xb), " ", len(y))
		for _, b := range []byte(x + xb + y + yb) {
			fmt.Fprint(&input, " ", b)
		}
		fmt.Fprintln(&input)
	}
	names := []string{"", "a", "aa", "é", "😀", "\ue000", "\x00"}
	gaps := []string{"", ",", ", \n\r\t"}
	values := []string{"null", "1", "10", "[]", `"é"`, `"😀"`, `"\ue000"`}
	member := func(name, gap, value string) string {
		quoted, _ := json.Marshal(name)
		return gap + string(quoted) + ":" + value
	}
	for _, x := range names {
		for _, y := range names {
			for _, gap := range gaps {
				add(x, member(x, gap, "1"), y, member(y, "", "10"))
				add(x, member(x, gap, "null"), y, member(y, "", "null"))
			}
		}
	}
	alphabet := []rune{'x', 'é', '😀', '\ue000', '\x00', '~', '/', '"'}
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		name := func() string {
			var b strings.Builder
			for range rng.Intn(10) {
				b.WriteRune(alphabet[rng.Intn(len(alphabet))])
			}
			return b.String()
		}
		for range 20_000 {
			x, y := name(), name()
			if rng.Intn(2) == 0 {
				y = x
			}
			add(x, member(x, gaps[rng.Intn(len(gaps))], values[rng.Intn(len(values))]),
				y, member(y, gaps[rng.Intn(len(gaps))], values[rng.Intn(len(values))]))
		}
	}
	for i, got := range check.LeanRows("godiff-jsontext-compare-object-member", len(rows), &input) {
		if want := strconv.Itoa(rows[i].Want); want != got {
			return fmt.Errorf("row %d %+v: Lean %q, want %q", i, rows[i], got, want)
		}
	}
	f, err := os.CreateTemp("", "golean-compare-object-member-*")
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
	if err := os.Setenv("GOLEAN_COMPARE_OBJECT_MEMBER", f.Name()); err != nil {
		return err
	}
	return check.TestInPackage("encoding/json/jsontext", "TestGoLeanCompareObjectMember",
		"difftest/encoding/json/jsontext/compare-object-member/testdata/compare_test.go")
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

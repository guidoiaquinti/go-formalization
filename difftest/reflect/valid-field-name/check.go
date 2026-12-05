package main

import (
	"fmt"
	"go/token"
	"log"
	"math/rand/v2"
	"os"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func run() error {
	data, err := os.CreateTemp("", "golean-reflect-valid-field-name-")
	if err != nil {
		return err
	}
	defer os.Remove(data.Name())
	defer data.Close()
	var records, input strings.Builder
	var wants []string
	add := func(name string) {
		want := strconv.FormatBool(token.IsIdentifier(name) || token.Lookup(name).IsKeyword())
		var row strings.Builder
		row.WriteByte('1')
		for i := range len(name) {
			fmt.Fprintf(&row, " %d", name[i])
		}
		fmt.Fprintln(&input, row.String())
		fmt.Fprintf(&records, "%s|%s\n", row.String(), want)
		wants = append(wants, want)
	}
	for i := range 256 {
		byteString := string([]byte{byte(i)})
		add(byteString)
		add("_" + byteString)
	}
	fragments := []string{"", "var", "_", "9", "λ", "３", "क", "\u0301", "𐐨", "😀", "\x00", "\xff", "\xe2", "\x82", "\xc0\xaf", "\xed\xa0\x80"}
	for _, a := range fragments {
		for _, b := range fragments {
			for _, c := range fragments {
				add(a + b + c)
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 512))
		for range 17000 {
			switch random.IntN(3) {
			case 0:
				b := make([]byte, random.IntN(17))
				for i := range b {
					b[i] = byte(random.Uint32())
				}
				add(string(b))
			case 1:
				r := rune(random.IntN(utf8.MaxRune + 1))
				if random.IntN(2) == 0 {
					add(string(r) + "_8")
				} else {
					add("_" + string(r))
				}
			case 2:
				alphabet := []rune("aZ_09λ٣क𐐨😀́")
				runes := make([]rune, random.IntN(11))
				for i := range runes {
					runes[i] = alphabet[random.IntN(len(alphabet))]
				}
				add(string(runes))
			}
		}
	}
	if _, err := data.WriteString(records.String()); err != nil {
		return err
	}
	if err := data.Close(); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_REFLECT_VALID_FIELD_NAME", data.Name()); err != nil {
		return err
	}
	defer os.Unsetenv("GOLEAN_REFLECT_VALID_FIELD_NAME")
	const dir = "difftest/reflect/valid-field-name/testdata/"
	if err := check.TestInPackage("reflect", "TestGoLeanValidFieldName", dir+"export_test.go", dir+"valid_field_name_test.go"); err != nil {
		return err
	}
	for i, got := range check.LeanRows("godiff-reflect-valid-field-name", len(wants), strings.NewReader(input.String())) {
		if got != wants[i] {
			return fmt.Errorf("case %d: Lean returned %q, want %q", i, got, wants[i])
		}
	}
	fmt.Printf("Go and Lean agree on %d reflect.isValidFieldName profiles.\n", len(wants))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

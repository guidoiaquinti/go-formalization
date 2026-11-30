package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Kind, Sign, Exp, InputPrec, Mode, OutPrec int
	Sig                                       uint64
	Prefix                                    []byte
	Want                                      string
}

func main() {
	type literal struct {
		fixture
		suffix [3]string
	}
	cases := []literal{
		{fixture{Kind: 1, Sig: 5, Exp: -4, InputPrec: 9, OutPrec: -1}, [3]string{"320p-10", "0x.ap-1", "0x1.4p-02"}},
		{fixture{Kind: 1, Sig: 33, Exp: -5, InputPrec: 8, OutPrec: 1}, [3]string{"132p-7", "0x.84p+1", "0x1.0p+00"}},
		{fixture{Kind: 1, Sig: 33, Exp: -5, InputPrec: 8, Mode: 1, OutPrec: 1}, [3]string{"132p-7", "0x.84p+1", "0x1.1p+00"}},
		{fixture{Kind: 1, Sign: 1, Sig: 33, Exp: -5, InputPrec: 8, Mode: 4, OutPrec: 1}, [3]string{"132p-7", "0x.84p+1", "0x1.1p+00"}},
		{fixture{Kind: 1, Sign: 1, Sig: 33, Exp: -5, InputPrec: 8, Mode: 5, OutPrec: 1}, [3]string{"132p-7", "0x.84p+1", "0x1.0p+00"}},
		{fixture{Kind: 1, Sig: 63, Exp: -5, InputPrec: 8, OutPrec: 1}, [3]string{"252p-7", "0x.fcp+1", "0x1.0p+01"}},
		{fixture{Kind: 1, Sig: 33, Exp: -5, InputPrec: 8, OutPrec: -9}, [3]string{"132p-7", "0x.84p+1", "0x1.08p+00"}},
		{fixture{Sign: 1, OutPrec: 2}, [3]string{"0", "0", "0x0.00p+00"}},
		{fixture{Kind: 2, OutPrec: 1}, [3]string{"+Inf", "+Inf", "+Inf"}},
		{fixture{Kind: 2, Sign: 1, OutPrec: -1}, [3]string{"-Inf", "-Inf", "-Inf"}},
	}
	prefix := []byte{255, 0, 124}
	prefixText := string(prefix)
	file, err := os.CreateTemp("", "float-binary-format-review-*")
	must(err)
	defer os.Remove(file.Name())
	enc := gob.NewEncoder(file)
	var input bytes.Buffer
	for i := range cases {
		c := &cases[i]
		c.Prefix = prefix
		direct := []string{"-", "-", "-"}
		if c.Kind != 2 {
			for j, s := range c.suffix {
				direct[j] = wire(prefixText + s)
			}
		}
		fields := direct
		for _, s := range c.suffix {
			if c.Kind != 2 && c.Sign != 0 {
				s = "-" + s
			}
			fields = append(fields, wire(prefixText+s), wire(s))
		}
		c.Want = strings.Join(fields, "|")
		must(enc.Encode(c.fixture))
		fmt.Fprintln(&input, c.Kind, c.Sign, c.Sig, c.Exp, c.InputPrec, c.Mode, c.OutPrec, 255, 0, 124)
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_FLOAT_BINARY_FORMAT", file.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanFloatBinaryFormat", "difftest/math/big/float-binary-format/testdata/format_test.go"))
	rows := check.LeanRows("godiff-math-big-float-binary-format", len(cases), &input)
	for i, got := range rows {
		if got != cases[i].Want {
			log.Fatalf("row %d: got %q want %q", i, got, cases[i].Want)
		}
	}
	for _, m := range []struct {
		row, column int
		wrong       string
	}{
		{0, 0, prefixText + "5p-4"}, {0, 1, prefixText + "0x.a0p-1"},
		{0, 2, prefixText + "0x1.4p-2"}, {1, 2, prefixText + "0x1.1p+00"},
		{2, 2, prefixText + "0x1.0p+00"}, {3, 2, prefixText + "0x1.0p+00"},
		{4, 2, prefixText + "0x1.1p+00"}, {5, 2, prefixText + "0x1.0p+00"},
		{6, 2, prefixText + "0x1.080p+00"}, {7, 4, "0"},
		{7, 8, "-0x0p+00"}, {8, 3, prefixText + "Inf"},
		{9, 7, prefixText + "--Inf"},
	} {
		if strings.Split(rows[m.row], "|")[m.column] == wire(m.wrong) {
			log.Fatalf("row %d column %d accepted mutant", m.row, m.column)
		}
	}
	fmt.Println("10 pinned Go and Lean binary formatting fixtures reject 13 incorrect observations")
}

func wire(s string) string {
	cells := make([]string, len(s))
	for i := range len(s) {
		cells[i] = strconv.Itoa(int(s[i]))
	}
	return strings.Join(cells, ",")
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

package syntax

import (
	"encoding/gob"
	"io"
	"os"
	"strconv"
	"strings"
	"testing"
)

type textFixture struct {
	Prefix, Code, Expression, Want string
	Args                           []string
	Start                          int
	Value                          uint32
	Instructions                   []Inst
	NilRunes                       []bool
}

func TestGoLeanProgramText(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_REGEXP_PROGRAM_TEXT"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	wire := func(fields []string) string {
		var result []string
		for _, field := range fields {
			octets := make([]string, len(field))
			for i := range octets {
				octets[i] = strconv.Itoa(int(field[i]))
			}
			result = append(result, strings.Join(octets, ","))
		}
		return strings.Join(result, "|")
	}
	decoder := gob.NewDecoder(file)
	rows := 0
	for {
		var row textFixture
		if err := decoder.Decode(&row); err != nil {
			if err == io.EOF {
				break
			}
			t.Fatal(err)
		}
		rows++
		for i := range row.Instructions {
			if !row.NilRunes[i] && row.Instructions[i].Rune == nil {
				row.Instructions[i].Rune = []rune{}
			}
		}
		p := Prog{Start: row.Start, Inst: row.Instructions}
		var i Inst
		if len(p.Inst) > 0 {
			i = p.Inst[0]
		}
		var arguments, inst, program strings.Builder
		arguments.WriteString(row.Prefix)
		inst.WriteString(row.Prefix)
		program.WriteString(row.Prefix)
		bw(&arguments, row.Args...)
		dumpInst(&inst, &i)
		dumpProg(&program, &p)
		code := ErrorCode(row.Code)
		expr := (&Error{Code: code, Expr: row.Expression}).Error()
		got := wire([]string{code.String(), expr, arguments.String(), u32(row.Value),
			i.String(), inst.String(), p.String(), program.String()})
		if got != row.Want {
			t.Fatalf("row %d: Go %q; Lean %q", rows, got, row.Want)
		}
	}
	if rows == 0 {
		t.Fatal("no regexp program text fixtures")
	}
	t.Logf("compared %d regexp program text fixtures", rows)
}

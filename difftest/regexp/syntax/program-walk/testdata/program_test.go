package syntax

import (
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"testing"
)

type walkFixture struct {
	Tag, Start   int
	Query        rune
	Instructions []Inst
	Want         string
}

func TestGoLeanProgramWalk(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_REGEXP_PROGRAM_WALK"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	catchBounds := func(call func() string) (output string) {
		defer func() {
			if fail := recover(); fail != nil {
				if !strings.Contains(fmt.Sprint(fail), "index out of range") {
					panic(fail)
				}
				output = "bounds"
			}
		}()
		return call()
	}
	decoder := gob.NewDecoder(file)
	rows := 0
	for {
		var row walkFixture
		if err := decoder.Decode(&row); err != nil {
			if err == io.EOF {
				break
			}
			t.Fatal(err)
		}
		rows++
		var got string
		if row.Tag == 0 {
			i := &row.Instructions[0]
			got = fmt.Sprintf("%d|%t", i.MatchRunePos(row.Query), i.MatchRune(row.Query))
		} else {
			p := Prog{Inst: row.Instructions, Start: row.Start}
			skipped := catchBounds(func() string {
				result := p.skipNop(uint32(row.Start))
				for i := range p.Inst {
					if result == &p.Inst[i] {
						return strconv.Itoa(i)
					}
				}
				t.Fatal("skipNop returned an unrelated instruction")
				return ""
			})
			prefix := catchBounds(func() string {
				text, complete := p.Prefix()
				bytes := make([]string, len(text))
				for i := range bytes {
					bytes[i] = strconv.Itoa(int(text[i]))
				}
				return fmt.Sprintf("%s:%t", strings.Join(bytes, ","), complete)
			})
			condition := catchBounds(func() string { return strconv.Itoa(int(p.StartCond())) })
			got = strings.Join([]string{skipped, prefix, condition}, "|")
		}
		if got != row.Want {
			t.Fatalf("row %+v: Go %q", row, got)
		}
	}
	if rows == 0 {
		t.Fatal("no program walk fixtures")
	}
	t.Logf("compared %d regexp program walk fixtures", rows)
}

package constant

import (
	"encoding/gob"
	"go/token"
	"io"
	"math/big"
	"os"
	"testing"
)

type compareSpecimen struct {
	Tag         int
	N, D, I, ID int64
	Raw         []byte
}

func TestGoLeanConstantCompare(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_CONSTANT_COMPARE"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	d := gob.NewDecoder(f)
	input := func(x compareSpecimen) Value {
		switch x.Tag {
		case 0:
			return MakeUnknown()
		case 1:
			return MakeBool(x.N != 0)
		case 2:
			return MakeString(string(x.Raw))
		case 3:
			return MakeInt64(x.N)
		case 4:
			return intVal{big.NewInt(x.N)}
		case 5:
			return ratVal{big.NewRat(x.N, x.D)}
		case 6:
			return complexVal{ratVal{big.NewRat(x.N, x.D)}, ratVal{big.NewRat(x.I, x.ID)}}
		default:
			return floatVal{newFloat().SetRat(big.NewRat(x.N, x.D))}
		}
	}
	for i := 0; ; i++ {
		var row struct {
			Op   int
			A, B compareSpecimen
			Want bool
		}
		if err := d.Decode(&row); err != nil {
			if err == io.EOF && i > 0 {
				t.Logf("%d pinned Compare rows", i)
				return
			}
			t.Fatal(err)
		}
		op := [...]token.Token{token.EQL, token.NEQ, token.LSS, token.LEQ, token.GTR, token.GEQ}[row.Op]
		if got := Compare(input(row.A), op, input(row.B)); got != row.Want {
			t.Fatalf("row %d %+v gave %t", i, row, got)
		}
	}
}

package constant

import (
	"encoding/gob"
	"fmt"
	"go/token"
	"io"
	"os"
	"testing"
)

func TestGoLeanIntegerOrders(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_CONSTANT_ORDERS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(f)
	catch := func(fn func() string) (result string) {
		defer func() {
			if value := recover(); value != nil {
				if reason, ok := value.(string); ok {
					result = "panic:" + reason
					return
				}
				panic(value)
			}
		}()
		return fn()
	}
	for row := 0; ; row++ {
		var c struct {
			Value                                   string
			Unknown                                 bool
			Direction, Count, Candidate, Comparison int
			Want                                    string
		}
		if err := dec.Decode(&c); err != nil {
			if err == io.EOF && row > 0 {
				t.Logf("%d pinned constant-order cases", row)
				return
			}
			t.Fatal(err)
		}
		value := MakeFromLiteral(c.Value, token.INT, 0)
		if c.Unknown {
			value = MakeUnknown()
		}
		shift := catch(func() string {
			op := [3]token.Token{token.SHL, token.SHR, token.ADD}[c.Direction]
			switch result := Shift(value, op, uint(c.Count)).(type) {
			case unknownVal:
				return "unknown"
			case int64Val:
				return "small:" + result.ExactString()
			case intVal:
				return "large:" + result.ExactString()
			default:
				t.Fatalf("unexpected result kind %T", result)
				return ""
			}
		})
		comparison := catch(func() string {
			op := [7]token.Token{token.EQL, token.NEQ, token.LSS, token.LEQ, token.GTR, token.GEQ, token.ADD}[c.Comparison]
			return fmt.Sprint(cmpZero(c.Candidate, op))
		})
		if got := shift + "|" + comparison; got != c.Want {
			t.Fatalf("row %d %+v got %q", row, c, got)
		}
	}
}

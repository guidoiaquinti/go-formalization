package big

import (
	"encoding/gob"
	"io"
	"os"
	"testing"
)

func TestGoLeanValidateBinaryOperands(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_VALIDATE_BINARY_OPERANDS"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	decoder := gob.NewDecoder(file)
	values := []*Float{
		nil,
		{},
		NewFloat(1),
		NewFloat(-1),
		new(Float).SetInf(false),
		{form: finite},
		{form: finite, mant: nat{1}},
	}
	for row := 0; ; row++ {
		var c struct {
			X, Y int
			Want string
		}
		if err := decoder.Decode(&c); err == io.EOF {
			return
		} else if err != nil {
			t.Fatal(err)
		}
		panicValue := func() (got any) {
			defer func() { got = recover() }()
			validateBinaryOperands(values[c.X], values[c.Y])
			return nil
		}()
		if message, ok := panicValue.(string); !ok || message != c.Want {
			t.Fatalf("row %d: Go panic %v (%T), Lean %q", row, panicValue, panicValue, c.Want)
		}
	}
}

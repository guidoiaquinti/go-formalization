package constanttime

import (
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"strconv"
	"testing"
)

type scalarFixture struct {
	Flag       bool
	ByteX      byte
	ByteY      byte
	IntX, IntY int32
	LessX      int
	LessY      int
	X, Y       int
	Want       string
}

func observeScalar(f func() int) (out string) {
	defer func() {
		if issue := recover(); issue != nil {
			if issue != "unreachable; must be intrinsicified" {
				panic(issue)
			}
			out = "panic"
		}
	}()
	return strconv.Itoa(f())
}

func TestGoLeanSubtleScalars(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_CRYPTO_SUBTLE_SCALARS"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	decoder := gob.NewDecoder(file)
	for {
		var c scalarFixture
		if err := decoder.Decode(&c); err != nil {
			if err == io.EOF {
				return
			}
			t.Fatal(err)
		}
		selector := 0
		if c.Flag {
			selector = 1
		}
		got := fmt.Sprintf("%s %s %s %s %s",
			observeScalar(func() int { return int(boolToUint8(c.Flag)) }),
			observeScalar(func() int { return ByteEq(c.ByteX, c.ByteY) }),
			observeScalar(func() int { return Eq(c.IntX, c.IntY) }),
			observeScalar(func() int { return LessOrEq(c.LessX, c.LessY) }),
			observeScalar(func() int { return Select(selector, c.X, c.Y) }))
		if got != c.Want {
			t.Fatalf("case %+v: Go got %q", c, got)
		}
	}
}

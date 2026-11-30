package subtle

import (
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"strconv"
	"testing"
)

type xorSpan struct {
	Arena, Start, Size int
}

type xorFixture struct {
	Memory [3][]byte
	Views  [3]xorSpan
	Want   string
}

func xorTestSlice(memory [3][]byte, view xorSpan) []byte {
	if view.Arena < 0 {
		return nil
	}
	return memory[view.Arena][view.Start : view.Start+view.Size]
}

func xorTestOutcome(c xorFixture) (out string) {
	status := ""
	defer func() {
		if issue := recover(); issue != nil {
			switch issue {
			case "subtle.XORBytes: dst too short":
				status = "short"
			case "subtle.XORBytes: invalid overlap":
				status = "overlap"
			default:
				panic(issue)
			}
		}
		out = fmt.Sprintf("%s x%x%x%x", status, c.Memory[0], c.Memory[1], c.Memory[2])
	}()
	status = strconv.Itoa(XORBytes(xorTestSlice(c.Memory, c.Views[0]),
		xorTestSlice(c.Memory, c.Views[1]), xorTestSlice(c.Memory, c.Views[2])))
	return ""
}

func TestGoLeanXorBytes(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_CRYPTO_XOR_BYTES"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	decoder := gob.NewDecoder(file)
	for {
		var c xorFixture
		if err := decoder.Decode(&c); err != nil {
			if err == io.EOF {
				return
			}
			t.Fatal(err)
		}
		if got := xorTestOutcome(c); got != c.Want {
			t.Fatalf("case %+v: Go got %q", c, got)
		}
	}
}

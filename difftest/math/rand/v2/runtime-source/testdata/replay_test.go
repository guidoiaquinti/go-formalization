package rand

import (
	"encoding/gob"
	"errors"
	"fmt"
	"io"
	"os"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

func describeRuntimeDraws(words []uint64, state []byte) string {
	var out strings.Builder
	for i, word := range words {
		if i != 0 {
			out.WriteByte(',')
		}
		out.WriteString(strconv.FormatUint(word, 10))
	}
	out.WriteByte('/')
	for i, value := range state {
		if i != 0 {
			out.WriteByte(',')
		}
		out.WriteString(strconv.Itoa(int(value)))
	}
	return out.String()
}

func TestGoLeanRuntimeSource(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_RAND_RUNTIME_SOURCE"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	input := gob.NewDecoder(file)
	for i := 0; ; i++ {
		var row struct {
			Seed  [4]uint64
			Count int
			Want  string
		}
		if err := input.Decode(&row); errors.Is(err, io.EOF) {
			if i == 0 {
				t.Fatal("no runtime stream fixtures")
			}
			t.Logf("both pinned runtime-source declarations matched all %d seeded transcripts", i)
			return
		} else if err != nil {
			t.Fatal(err)
		}
		a, b := make([]uint64, row.Count), make([]uint64, row.Count)
		stateA := runtime.GoLeanReplayRandom(row.Seed, runtime_rand, a)
		stateB := runtime.GoLeanReplayRandom(row.Seed, runtimeSource{}.Uint64, b)
		got := fmt.Sprintf("%s|%s", describeRuntimeDraws(a, stateA), describeRuntimeDraws(b, stateB))
		if got != row.Want {
			t.Fatalf("row %d seed %x count %d: Go = %q, Lean = %q", i, row.Seed, row.Count, got, row.Want)
		}
	}
}

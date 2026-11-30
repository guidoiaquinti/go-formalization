package rand

import (
	"encoding/gob"
	"fmt"
	"io"
	"math"
	"os"
	"strconv"
	"strings"
	"testing"
)

type zigguratSourceEnd struct{}

type zigguratSource struct {
	words []uint64
	pulls int
}

func (s *zigguratSource) Uint64() uint64 {
	i := s.pulls
	s.pulls++
	if i >= len(s.words) {
		panic(zigguratSourceEnd{})
	}
	return s.words[i]
}

func sampleZiggurat(s *zigguratSource, call func() float64) (text string) {
	defer func() {
		if failure := recover(); failure != nil {
			if _, expected := failure.(zigguratSourceEnd); !expected {
				panic(failure)
			}
			text = fmt.Sprintf("source:%d", s.pulls)
		}
	}()
	value := call()
	return fmt.Sprintf("%d:%d", math.Float64bits(value), s.pulls)
}

func nativeZigguratTables() string {
	var out []string
	words := func(table []uint32) {
		for _, word := range table {
			out = append(out, strconv.FormatUint(uint64(word), 10))
		}
	}
	floats := func(table []float32) {
		for _, word := range table {
			out = append(out, strconv.FormatUint(uint64(math.Float32bits(word)), 10))
		}
	}
	words(ke[:])
	floats(we[:])
	floats(fe[:])
	words(kn[:])
	floats(wn[:])
	floats(fn[:])
	return strings.Join(out, ",")
}

func TestGoLeanZiggurat(t *testing.T) {
	type fixture struct {
		Table bool
		Words []uint64
		Want  string
	}
	file, err := os.Open(os.Getenv("GOLEAN_ZIGGURAT"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	decoder := gob.NewDecoder(file)
	saved := globalRand
	defer func() { globalRand = saved }()
	for i := 0; ; i++ {
		var c fixture
		if err := decoder.Decode(&c); err == io.EOF {
			t.Logf("%d scripted Go sampler inputs matched for each declaration, and all 1152 table words matched", i-1)
			return
		} else if err != nil {
			t.Fatal(err)
		}
		if c.Table {
			if got := nativeZigguratTables(); got != c.Want {
				t.Fatal("Lean ziggurat table words differ from pinned Go")
			}
			continue
		}
		var out []string
		for _, replay := range []func(*Rand) float64{
			(*Rand).ExpFloat64, (*Rand).NormFloat64,
			func(_ *Rand) float64 { return ExpFloat64() },
			func(_ *Rand) float64 { return NormFloat64() },
		} {
			source := &zigguratSource{words: c.Words}
			r := New(source)
			globalRand = r
			out = append(out, sampleZiggurat(source, func() float64 { return replay(r) }))
		}
		if got := strings.Join(out, "|"); got != c.Want {
			t.Fatalf("row %d words=%v: Go got %s, Lean got %s", i, c.Words, got, c.Want)
		}
	}
}

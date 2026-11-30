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

type zipfSourceEnd struct{}

type zipfSource struct {
	words []uint64
	draws int
}

func (s *zipfSource) Uint64() uint64 {
	index := s.draws
	s.draws++
	if index >= len(s.words) {
		panic(zipfSourceEnd{})
	}
	return s.words[index]
}

func observeZipfDraw(z *Zipf) (status string, value uint64) {
	defer func() {
		switch failure := recover(); failure {
		case nil:
		case "rand: nil Zipf":
			status = "nil"
		case zipfSourceEnd{}:
			status = "source"
		default:
			panic(failure)
		}
	}()
	return "ok", z.Uint64()
}

func TestGoLeanZipf(t *testing.T) {
	type row struct {
		S, V, Imax, H, Inverse uint64
		Words                  []uint64
		Want                   string
	}
	file, err := os.Open(os.Getenv("GOLEAN_ZIPF"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	decoder := gob.NewDecoder(file)
	valid, retries, exhausted := 0, 0, 0
	for i := 0; ; i++ {
		var c row
		if err := decoder.Decode(&c); err == io.EOF {
			if retries == 0 || exhausted == 0 {
				t.Fatalf("missing retry or callback exhaustion: %d retries, %d exhausted", retries, exhausted)
			}
			t.Logf("%d pinned Zipf rows, %d valid constructors/helper pairs, %d retries and %d exhausted", i, valid, retries, exhausted)
			return
		} else if err != nil {
			t.Fatal(err)
		}
		src := &zipfSource{words: c.Words}
		receiver := New(src)
		z := NewZipf(receiver, math.Float64frombits(c.S), math.Float64frombits(c.V), c.Imax)
		fields := "nil"
		if z != nil {
			if z.r != receiver || src.draws != 0 {
				t.Fatalf("row %d: constructor changed or consumed its supplied source", i)
			}
			valid++
			var wire []string
			for _, f := range []float64{z.imax, z.v, z.q, z.s, z.oneminusQ, z.oneminusQinv,
				z.hxm, z.hx0minusHxm, z.h(math.Float64frombits(c.H)), z.hinv(math.Float64frombits(c.Inverse))} {
				wire = append(wire, strconv.FormatUint(math.Float64bits(f), 10))
			}
			fields = strings.Join(wire, ",")
		}
		status, value := observeZipfDraw(z)
		if src.draws > 1 {
			retries++
		}
		if status == "source" {
			exhausted++
		}
		got := fmt.Sprintf("%s|%s:%d:%d", fields, status, value, src.draws)
		if got != c.Want {
			t.Fatalf("row %d s=%x v=%x imax=%d h=%x inv=%x words=%v: Go got %s, Lean got %s",
				i, c.S, c.V, c.Imax, c.H, c.Inverse, c.Words, got, c.Want)
		}
	}
}

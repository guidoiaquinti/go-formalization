package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math"
	"math/rand/v2"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	S, V, Imax, H, Inverse uint64
	Words                  []uint64
	Want                   string
}

type script struct {
	words []uint64
	next  int
}

type exhausted struct{}

func (s *script) Uint64() uint64 {
	i := s.next
	s.next++
	if i >= len(s.words) {
		panic(exhausted{})
	}
	return s.words[i]
}

func observe(words []uint64) (out string) {
	s := &script{words: words}
	defer func() {
		if failure := recover(); failure != nil {
			if failure != (exhausted{}) {
				panic(failure)
			}
			out = fmt.Sprintf("source:0:%d", s.next)
		}
	}()
	z := rand.NewZipf(rand.New(s), 2, 1, 31)
	k := z.Uint64()
	return fmt.Sprintf("ok:%d:%d", k, s.next)
}

func main() {
	const max = (1 << 53) - 1
	const fields = "4629418941960159232,4607182418800017408,4611686018427387904,4601985957691512984,13830554455654793216,13830554455654793216,13807897885221713951,13833418283110146762,13830554455654793216,0"
	makeFixture := func(s, v float64, words []uint64, want string) fixture {
		return fixture{math.Float64bits(s), math.Float64bits(v), 31, 0, math.Float64bits(-1), words, want}
	}
	cases := []fixture{
		makeFixture(1, 1, []uint64{max}, "nil|nil:0:0"),
		makeFixture(2, 0.5, []uint64{max}, "nil|nil:0:0"),
		makeFixture(2, 1, nil, fields+"|source:0:1"),
		makeFixture(2, 1, []uint64{0, max}, fields+"|ok:0:2"),
		makeFixture(2, 1, []uint64{max}, fields+"|ok:0:1"),
	}
	for _, c := range cases[:2] {
		s, v := math.Float64frombits(c.S), math.Float64frombits(c.V)
		r := rand.New(&script{words: c.Words})
		if rand.NewZipf(r, s, v, c.Imax) != nil ||
			rand.NewZipf(r, math.Max(s, 2), math.Max(v, 1), c.Imax) == nil {
			log.Fatal("constructor parameter normalization failed to distinguish the rejection gate")
		}
	}
	if got := observe(cases[3].Words); got != "ok:0:2" {
		log.Fatalf("two-draw proposal fixture changed: %s", got)
	}
	if mutant := observe([]uint64{0, max >> 11}); mutant == "ok:0:2" {
		log.Fatal("using the high 53 bits instead of the low 53 survived")
	}
	for _, profile := range []int{0, 1, 2} {
		var input bytes.Buffer
		for _, c := range cases {
			fmt.Fprint(&input, profile, " ", c.S, " ", c.V, " ", c.Imax, " ", c.H, " ", c.Inverse)
			for _, word := range c.Words {
				fmt.Fprint(&input, " ", word)
			}
			fmt.Fprintln(&input)
		}
		for i, got := range check.LeanRows("godiff-rand-v2-zipf", len(cases), &input) {
			if got != cases[i].Want {
				log.Fatalf("profile %d row %d: got %q, want %q", profile, i, got, cases[i].Want)
			}
			switch i {
			case 3:
				raw, draw, _ := strings.Cut(got, "|")
				parts := strings.Split(raw, ",")
				// At v=1, q=2 and h input 0, dropping the reciprocal returns +1.
				// At inverse input -1, omitting the offset also returns +1.
				one := fmt.Sprint(math.Float64bits(1))
				if parts[8] == one || parts[9] == one || draw == "ok:32:1" {
					log.Fatal("forward scaling, inverse offset, or first-proposal mutation survived")
				}
			}
		}
	}
	file, err := os.CreateTemp("", "golean-zipf-review-*.gob")
	must(err)
	defer os.Remove(file.Name())
	encoder := gob.NewEncoder(file)
	for _, c := range cases {
		must(encoder.Encode(c))
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_ZIPF", file.Name()))
	must(check.TestInPackage("math/rand/v2", "TestGoLeanZipf", "difftest/math/rand/v2/zipf/testdata/zipf_test.go"))
	fmt.Println("Five native rows and five Lean rows per profile passed; constructor gates, helper scaling and offset, and draw mutations rejected.")
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math"
	"math/rand"
	"os"
	"runtime"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
	"github.com/guidoiaquinti/go-formalization/difftest/strconv/internal/quotecheck"
)

type fixture struct {
	Func, Input, Message string
	Base, Bits           int
	Want                 [4]string
}

type cause struct {
	calls   int
	message string
	failure bool
}

func (e *cause) Error() string {
	e.calls++
	if e.failure {
		panic("callback panic")
	}
	return e.message
}

func display(e *strconv.NumError) (text string) {
	defer func() {
		if problem := recover(); problem != nil {
			if _, ok := problem.(runtime.Error); !ok && problem != "callback panic" {
				panic(problem)
			}
			text = "panic"
		}
	}()
	return fmt.Sprintf("x%x", e.Error())
}

func expected(c fixture) ([4]string, []string) {
	field := fmt.Sprintf("x%x|x%x|", c.Func, c.Input)
	return [4]string{
		field + "syntax", field + "range",
		field + fmt.Sprintf("x%x", "invalid base "+strconv.FormatInt(int64(c.Base), 10)),
		field + fmt.Sprintf("x%x", "invalid bit size "+strconv.FormatInt(int64(c.Bits), 10)),
	}, []string{
		"panic", "panic", "panic",
		fmt.Sprintf("x%x", "strconv."+c.Func+": parsing "+quotecheck.QuoteString(c.Input, '"', false, false)+": "+c.Message),
	}
}

func main() {
	bounds := []int{math.MinInt, -1, 0, 1, 2, 10, 36, 37, 63, 64, 65, math.MaxInt}
	var cases []fixture
	for _, base := range bounds {
		for _, bits := range bounds {
			for _, n := range []string{"", "12", "-0x", "a\x00\xff\n\"", "é∞"} {
				cases = append(cases, fixture{Func: "Parse\x00\xff", Input: n, Message: "bad\x00\xff", Base: base, Bits: bits})
			}
		}
	}
	fixed := len(cases)
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		word := func() string {
			data := make([]byte, random.Intn(13))
			random.Read(data)
			return string(data)
		}
		for range 20_000 {
			cases = append(cases, fixture{Func: word(), Input: word(), Message: word(),
				Base: int(random.Uint64()), Bits: int(random.Uint64())})
		}
	}
	var input bytes.Buffer
	for _, c := range cases {
		fmt.Fprint(&input, strconv.IntSize, " ", c.Base, " ", c.Bits, " ", len(c.Func), " ", len(c.Input))
		for _, field := range []string{c.Func, c.Input, c.Message} {
			for i := range len(field) {
				fmt.Fprint(&input, " ", field[i])
			}
		}
		input.WriteByte('\n')
	}
	file, err := os.CreateTemp("", "golean-strconv-number-errors")
	must(err)
	defer os.Remove(file.Name())
	defer file.Close()
	encoder := gob.NewEncoder(file)
	for i, lean := range check.LeanRows("godiff-strconv-number-errors", len(cases), &input) {
		c := cases[i]
		wants, wantMessages := expected(c)
		for j, receiver := range []*strconv.NumError{nil, {Func: c.Func, Num: c.Input}} {
			if got := display(receiver); got != wantMessages[j] {
				log.Fatalf("case %+v: panic fixture got %q", c, got)
			}
		}
		for j, failure := range []bool{true, false} {
			reason := &cause{message: c.Message, failure: failure}
			got := display(&strconv.NumError{Func: c.Func, Num: c.Input, Err: reason})
			if got != wantMessages[2+j] || reason.calls != 1 {
				log.Fatalf("case %+v: NumError.Error got %q with %d calls", c, got, reason.calls)
			}
		}
		fields := append([]string{}, wants[:]...)
		fields = append(fields, wants[:]...)
		fields = append(fields, "id0", "id1", "id2")
		want := strings.Join(append(fields, wantMessages...), " ")
		if lean != want {
			log.Fatalf("case %+v: Lean got %q, want %q", c, lean, want)
		}
		c.Want = wants
		must(encoder.Encode(c))
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_STRCONV_NUMBER_ERRORS", file.Name()))
	must(check.TestInPackage("strconv", "TestGoLeanNumberErrors",
		"difftest/strconv/number-errors/testdata/export_test.go",
		"difftest/strconv/number-errors/testdata/number_errors_test.go"))
	fmt.Printf("%d error cases agree, including %d boundaries and seeds 17, 2718, 65537\n", len(cases), fixed)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

package main

import (
	"bytes"
	"encoding/json/jsontext"
	"fmt"
	"log"
	"math"
	"math/rand"
	"runtime"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Pointer, Text, LongRendering string
	Offset                       int64
	Present                      bool
	Cause                        int
}

type diagnosticCause struct {
	text    string
	panics  bool
	invoked int
}

func (e *diagnosticCause) Error() string {
	e.invoked++
	if e.panics {
		panic("fixture diagnostic panic")
	}
	return e.text
}

func native(c fixture) (out string) {
	probe := &diagnosticCause{text: c.Text, panics: c.Cause == 2}
	defer func() {
		if issue := recover(); issue != nil {
			if _, ok := issue.(runtime.Error); !ok && issue != "fixture diagnostic panic" {
				panic(issue)
			}
			out = "panic"
		}
		wantCalls := 0
		if c.Present && (c.Cause == 1 || c.Cause == 2) {
			wantCalls = 1
		}
		if probe.invoked != wantCalls {
			log.Fatalf("case %+v: underlying Error called %d times, want %d", c, probe.invoked, wantCalls)
		}
	}()
	var err *jsontext.SyntacticError
	if c.Present {
		causes := []error{nil, probe, probe, jsontext.ErrDuplicateName, fmt.Errorf("wrap: %w", jsontext.ErrDuplicateName)}
		err = &jsontext.SyntacticError{ByteOffset: c.Offset, JSONPointer: jsontext.Pointer(c.Pointer), Err: causes[c.Cause]}
	}
	return fmt.Sprintf("x%x", err.Error())
}

var unescapePointer = strings.NewReplacer("~1", "/", "~0", "~")

func expected(c fixture) string {
	if !c.Present || c.Cause == 2 {
		return "panic"
	}
	pointer, offset := c.Pointer, c.Offset
	message := ""
	switch c.Cause {
	case 0:
		message = "syntactic error"
	case 1:
		message = c.Text
	case 3:
		index := strings.LastIndexByte(pointer, '/')
		message = "duplicate object member name " + strconv.Quote(unescapePointer.Replace(pointer[index+1:]))
		pointer = pointer[:max(0, index)]
		offset = 0
	case 4:
		message = "wrap: duplicate object member name"
	}
	if len(pointer) > 100 {
		if c.LongRendering == "" {
			log.Fatalf("missing independent long pointer fixture: %+v", c)
		}
		pointer = c.LongRendering
	}
	if pointer != "" {
		message += " within " + strconv.Quote(pointer)
	}
	if offset > 0 {
		message += " after offset " + strconv.FormatInt(offset, 10)
	}
	return fmt.Sprintf("x%x", "jsontext: "+message)
}

func main() {
	var cases []fixture
	for _, present := range []bool{false, true} {
		for cause := range 5 {
			for _, pointer := range []string{"", "/", "/outer/inner", "/~0/~1", "/~01", "/a/b/", "bare", "/x\x00\xff"} {
				for _, offset := range []int64{math.MinInt64, -1, 0, 1, 100, math.MaxInt64} {
					cases = append(cases, fixture{Pointer: pointer, Text: "message\xff", Present: present, Cause: cause, Offset: offset})
				}
			}
		}
	}
	for _, data := range [][2]string{
		{"/" + strings.Repeat("a", 98), ""},
		{"/" + strings.Repeat("b", 99), ""},
		{"/" + strings.Repeat("c", 100), "/" + strings.Repeat("c", 49) + "…" + strings.Repeat("c", 50)},
		{"/first/" + strings.Repeat("x", 120) + "/last", "/first/…/last"},
		{"/" + strings.Repeat("é", 80), "/" + strings.Repeat("é", 24) + "…" + strings.Repeat("é", 25)},
	} {
		for cause := range 5 {
			pointer := data[0]
			if cause == 3 {
				pointer += "/nested~1name"
			}
			cases = append(cases, fixture{Pointer: pointer, LongRendering: data[1], Text: "bad", Offset: 7,
				Present: true, Cause: cause})
		}
	}
	fixed := len(cases)
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for i := range 20_000 {
			var pointer strings.Builder
			for range random.Intn(7) {
				pointer.WriteByte('/')
				for range random.Intn(9) {
					const alphabet = "ab~/01\x00\xff"
					pointer.WriteByte(alphabet[random.Intn(len(alphabet))])
				}
			}
			text := make([]byte, random.Intn(15))
			random.Read(text)
			cases = append(cases, fixture{Pointer: pointer.String(), Text: string(text), Offset: int64(random.Uint64()),
				Present: i%8 != 0, Cause: random.Intn(5)})
		}
	}

	var input bytes.Buffer
	for _, c := range cases {
		present := 0
		if c.Present {
			present = 1
		}
		fmt.Fprint(&input, present, " ", c.Cause, " ", c.Offset, " ", len(c.Pointer))
		for _, field := range []string{c.Pointer, c.Text} {
			for i := range len(field) {
				fmt.Fprint(&input, " ", field[i])
			}
		}
		input.WriteByte('\n')
	}
	for i, lean := range check.LeanRows("godiff-jsontext-syntactic-display", len(cases), &input) {
		c := cases[i]
		want := expected(c)
		if got := native(c); got != want || lean != want {
			log.Fatalf("case %+v: Go %q, Lean %q, want %q", c, got, lean, want)
		}
	}
	fmt.Printf("%d diagnostic cases agree, including %d boundaries and seeds 17, 2718, 65537\n", len(cases), fixed)
}

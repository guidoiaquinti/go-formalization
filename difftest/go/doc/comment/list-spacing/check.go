package main

import (
	"fmt"
	"go/doc/comment"
	"log"
	"math/rand/v2"
	"runtime"
	"slices"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type spacingCase struct {
	nilReceiver bool
	before      bool
	between     bool
	counts      []int
}

func makeCases() []spacingCase {
	cases := []spacingCase{{nilReceiver: true}}
	var addPatterns func([]int)
	addPatterns = func(counts []int) {
		for _, before := range []bool{false, true} {
			for _, between := range []bool{false, true} {
				cases = append(cases, spacingCase{false, before, between, slices.Clone(counts)})
			}
		}
		if len(counts) == 5 {
			return
		}
		for _, count := range []int{-1, 0, 1, 2} {
			addPatterns(append(counts, count))
		}
	}
	addPatterns(nil)

	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			counts := make([]int, random.IntN(33))
			for i := range counts {
				switch random.IntN(8) {
				case 0:
					counts[i] = -1
				case 1:
					counts[i] = 0
				case 2:
					counts[i] = 2 + random.IntN(63)
				default:
					counts[i] = 1
				}
			}
			cases = append(cases, spacingCase{false, random.IntN(2) == 1, random.IntN(2) == 1, counts})
		}
	}
	return cases
}

func (c spacingCase) encode(input *strings.Builder) {
	if c.nilReceiver {
		fmt.Fprintln(input, "nil")
		return
	}
	flags := map[bool]int{false: 0, true: 1}
	fmt.Fprint(input, flags[c.before], " ", flags[c.between])
	for _, count := range c.counts {
		if count < 0 {
			fmt.Fprint(input, " nil")
		} else {
			fmt.Fprint(input, " ", count)
		}
	}
	fmt.Fprintln(input)
}

func (c spacingCase) expected(forced bool) string {
	if c.nilReceiver {
		return "panic"
	}
	if forced {
		return "true"
	}
	first := slices.IndexFunc(c.counts, func(count int) bool { return count != 1 })
	if first == -1 {
		return "false"
	}
	if c.counts[first] < 0 {
		return "panic"
	}
	return "true"
}

func (c spacingCase) list() *comment.List {
	if c.nilReceiver {
		return nil
	}
	list := &comment.List{ForceBlankBefore: c.before, ForceBlankBetween: c.between}
	paragraph := new(comment.Paragraph)
	for _, count := range c.counts {
		var item *comment.ListItem
		if count >= 0 {
			item = &comment.ListItem{Content: make([]comment.Block, count)}
			for i := range item.Content {
				item.Content[i] = paragraph
			}
		}
		list.Items = append(list.Items, item)
	}
	return list
}

func observe(call func() bool) (result string) {
	defer func() {
		if recover() != nil {
			result = "panic"
		}
	}()
	return strconv.FormatBool(call())
}

func main() {
	cases := makeCases()
	var input strings.Builder
	for _, c := range cases {
		c.encode(&input)
	}
	for i, model := range check.LeanRows("godiff-doc-comment-list-spacing", len(cases), strings.NewReader(input.String())) {
		c := cases[i]
		list := c.list()
		actual := observe(list.BlankBefore) + " " + observe(list.BlankBetween)
		expected := c.expected(c.before || c.between) + " " + c.expected(c.between)
		if actual != expected || model != expected {
			log.Fatalf("case %d %+v: Go=%q, Lean=%q, expected=%q", i, c, actual, model, expected)
		}
	}
	fmt.Printf("List.BlankBefore and List.BlankBetween: %s (%s/%s) and Lean agree on %d cases (PCG seeds 17, 103, 2027, stream 0)\n",
		runtime.Version(), runtime.GOOS, runtime.GOARCH, len(cases))
}

package main

import (
	"fmt"
	"go/doc/comment"
	"log"
	"strconv"
)

func outcome(call func() bool) (result string) {
	defer func() {
		if recover() != nil {
			result = "panic"
		}
	}()
	return strconv.FormatBool(call())
}

func main() {
	single := &comment.ListItem{Content: []comment.Block{new(comment.Paragraph)}}
	empty := new(comment.ListItem)
	cases := []struct {
		name        string
		list        *comment.List
		wantBefore  string
		wantBetween string
	}{
		{"nil receiver", nil, "panic", "panic"},
		{"empty list", new(comment.List), "false", "false"},
		{"unit item", &comment.List{Items: []*comment.ListItem{single}}, "false", "false"},
		{"zero count before nil", &comment.List{Items: []*comment.ListItem{single, empty, nil}}, "true", "true"},
		{"nil before zero count", &comment.List{Items: []*comment.ListItem{single, nil, empty}}, "panic", "panic"},
		{"before flag shields nil", &comment.List{ForceBlankBefore: true, Items: []*comment.ListItem{nil}}, "true", "panic"},
		{"between flag shields nil", &comment.List{ForceBlankBetween: true, Items: []*comment.ListItem{nil}}, "true", "true"},
	}
	var eagerFailures, multiOnlyFailures int
	for _, c := range cases {
		if got := outcome(c.list.BlankBefore); got != c.wantBefore {
			log.Fatalf("%s: BlankBefore = %s, want %s", c.name, got, c.wantBefore)
		}
		if got := outcome(c.list.BlankBetween); got != c.wantBetween {
			log.Fatalf("%s: BlankBetween = %s, want %s", c.name, got, c.wantBetween)
		}
		eagerBefore := outcome(func() bool { return c.list.BlankBetween() || c.list.ForceBlankBefore })
		if eagerBefore != c.wantBefore {
			eagerFailures++
			fmt.Printf("eager before mutant, %s: %s vs %s\n", c.name, eagerBefore, c.wantBefore)
		}
		multiOnlyBetween := outcome(func() bool {
			if c.list.ForceBlankBetween {
				return true
			}
			for _, item := range c.list.Items {
				if len(item.Content) > 1 {
					return true
				}
			}
			return false
		})
		if multiOnlyBetween != c.wantBetween {
			multiOnlyFailures++
			fmt.Printf("multiple-only between mutant, %s: %s vs %s\n", c.name, multiOnlyBetween, c.wantBetween)
		}
	}
	if eagerFailures != 1 || multiOnlyFailures != 1 {
		log.Fatalf("mutant failure counts: eager before=%d, multiple-only between=%d, want one each", eagerFailures, multiOnlyFailures)
	}
	fmt.Printf("Go passed %d cases per method and the control rejected both mutants\n", len(cases))
}

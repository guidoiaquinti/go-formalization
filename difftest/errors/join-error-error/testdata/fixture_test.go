package errors_test

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
	"slices"
	"strings"
	"testing"
)

type joinTextChild struct {
	id     int
	text   string
	calls  *[]int
	panics bool
}

func (c *joinTextChild) Error() string {
	*c.calls = append(*c.calls, c.id)
	if c.panics {
		panic(c)
	}
	return c.text
}

type joinTextSlot struct {
	isNil  bool
	panics bool
	text   string
}

func callJoinErrorText(children []error, absent bool) (text string, panicValue any) {
	defer func() { panicValue = recover() }()
	return errors.GoLeanJoinErrorError(children, absent), nil
}

func TestGoLeanJoinErrorText(t *testing.T) {
	var rows strings.Builder
	add := func(absent bool, slots []joinTextSlot) {
		var gotCalls, wantCalls []int
		var textParts []string
		var wantPanicChild *joinTextChild
		fails := absent || len(slots) == 0
		children := make([]error, len(slots))
		if absent {
			rows.WriteString("0")
		} else {
			rows.WriteString("1")
		}
		for i, slot := range slots {
			id := i + 1
			if slot.isNil {
				rows.WriteString(" 0")
				fails = true
				continue
			}
			child := &joinTextChild{id: id, text: slot.text, calls: &gotCalls, panics: slot.panics}
			children[i] = child
			if slot.panics {
				fmt.Fprintf(&rows, " 1 %d", id)
			} else {
				fmt.Fprintf(&rows, " 2 %d %d", id, len(slot.text))
				for _, b := range []byte(slot.text) {
					fmt.Fprintf(&rows, " %d", b)
				}
			}
			if !fails {
				wantCalls = append(wantCalls, id)
				if slot.panics {
					fails, wantPanicChild = true, child
				} else {
					textParts = append(textParts, slot.text)
				}
			}
		}
		observed, panicValue := callJoinErrorText(children, absent)
		if !slices.Equal(gotCalls, wantCalls) || (panicValue != nil) != fails {
			t.Fatalf("unexpected call trace or panic for %v: got %v, want %v", slots, gotCalls, wantCalls)
		}
		if wantPanicChild != nil && panicValue != wantPanicChild {
			t.Fatal("delegate panicked with a different value")
		}
		rows.WriteString("|calls")
		for _, id := range wantCalls {
			fmt.Fprintf(&rows, " %d", id)
		}
		if fails {
			rows.WriteString(" panic\n")
			return
		}
		want := strings.Join(textParts, "\n")
		if observed != want {
			t.Fatalf("Error = %x, want %x", observed, want)
		}
		rows.WriteString(" text")
		for _, b := range []byte(want) {
			fmt.Fprintf(&rows, " %d", b)
		}
		rows.WriteByte('\n')
	}
	add(true, nil)
	for _, slots := range [][]joinTextSlot{
		nil, {{text: ""}}, {{text: ""}, {text: ""}}, {{text: "a\n"}, {text: "\x00\xff"}, {text: ""}},
		{{isNil: true}}, {{text: "a"}, {isNil: true}, {text: "unused"}},
		{{panics: true}, {text: "unused"}}, {{text: "a"}, {panics: true}, {text: "unused"}},
	} {
		add(false, slots)
	}
	for i := range 256 {
		add(false, []joinTextSlot{{text: string([]byte{byte(i)})}})
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 17_000 {
			slots := make([]joinTextSlot, 1+random.IntN(5))
			for i := range slots {
				bytes := make([]byte, random.IntN(13))
				for j := range bytes {
					bytes[j] = byte(random.Uint32())
				}
				slots[i].text = string(bytes)
				switch random.IntN(20) {
				case 0:
					slots[i].isNil = true
				case 1:
					slots[i].panics = true
				}
			}
			add(false, slots)
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_JOIN_ERROR_TEXT_ROWS"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}

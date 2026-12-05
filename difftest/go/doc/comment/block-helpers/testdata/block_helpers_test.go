package comment

import (
	"fmt"
	"math/rand/v2"
	"os"
	"strings"
	"testing"
)

func reviewIncReference(input string) string {
	lastStop := -1
	for i := range len(input) {
		if input[i] < '9' {
			lastStop = i
		}
	}
	if lastStop < 0 {
		return "1" + strings.Repeat("0", len(input))
	}
	return input[:lastStop] + string([]byte{input[lastStop] + 1}) + strings.Repeat("0", len(input)-lastStop-1)
}

func boolFlag(value bool) int {
	if value {
		return 1
	}
	return 0
}

func observeBlank(x Block) (r string) {
	defer func() {
		if recover() != nil {
			r = "panic"
		}
	}()
	return fmt.Sprint(blankBefore(x))
}

func TestGoLeanBlockHelpers(t *testing.T) {
	var rows strings.Builder
	addInc := func(raw, want string) {
		t.Helper()
		got := inc(raw)
		if got != want {
			t.Fatalf("inc(%q) = %q, want %q", raw, got, want)
		}
		rows.WriteByte('0')
		for i := range len(raw) {
			fmt.Fprintf(&rows, " %d", raw[i])
		}
		rows.WriteString("|bytes:")
		for i := range len(got) {
			if i != 0 {
				rows.WriteByte(',')
			}
			fmt.Fprint(&rows, got[i])
		}
		rows.WriteByte('\n')
	}
	for i := range 256 {
		raw := string([]byte{byte(i)})
		addInc(raw, reviewIncReference(raw))
	}
	for _, f := range []struct{ raw, want string }{
		{"", "1"}, {"9", "10"}, {"099", "100"}, {"9999", "10000"},
		{"0017", "0018"}, {"A9", "100"}, {"/9", "00"}, {"x8\xff", "x90"},
		{"\xff/\x80", "\xff00"}, {"\x009", "\x010"}, {"\x80\xff", "100"},
	} {
		addInc(f.raw, f.want)
	}

	for _, x := range []Block{nil, &Heading{}, (*Heading)(nil), &Code{}, (*Code)(nil), &Paragraph{}, (*Paragraph)(nil)} {
		if got := observeBlank(x); got != "true" {
			t.Fatalf("blankBefore(%T) = %s, want true", x, got)
		}
		fmt.Fprintln(&rows, "1|true")
	}
	if got := observeBlank((*List)(nil)); got != "panic" {
		t.Fatalf("blankBefore(typed nil *List) = %s, want panic", got)
	}
	fmt.Fprintln(&rows, "2|panic")
	addList := func(before, between bool, counts []int) {
		t.Helper()
		l := &List{ForceBlankBefore: before, ForceBlankBetween: between}
		for _, count := range counts {
			if count < 0 {
				l.Items = append(l.Items, nil)
			} else {
				l.Items = append(l.Items, &ListItem{Content: make([]Block, count)})
			}
		}
		want := "false"
		if before || between {
			want = "true"
		} else {
			for _, count := range counts {
				if count < 0 {
					want = "panic"
					break
				}
				if count != 1 {
					want = "true"
					break
				}
			}
		}
		got := observeBlank(l)
		if got != want {
			t.Fatalf("blankBefore list before=%t between=%t counts=%v: got %s want %s", before, between, counts, got, want)
		}
		fmt.Fprintf(&rows, "3 %d %d", boolFlag(before), boolFlag(between))
		for _, count := range counts {
			fmt.Fprintf(&rows, " %d", count)
		}
		fmt.Fprintf(&rows, "|%s\n", got)
	}
	var exhaust func([]int)
	exhaust = func(counts []int) {
		for _, before := range []bool{false, true} {
			for _, between := range []bool{false, true} {
				addList(before, between, counts)
			}
		}
		if len(counts) == 3 {
			return
		}
		for _, count := range []int{-1, 0, 1, 2} {
			exhaust(append(counts, count))
		}
	}
	exhaust(nil)
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 17_000 {
			raw := make([]byte, random.IntN(21))
			for j := range raw {
				if random.IntN(2) == 0 {
					raw[j] = byte('0' + random.IntN(10))
				} else {
					raw[j] = byte(random.Uint32())
				}
			}
			addInc(string(raw), reviewIncReference(string(raw)))
			counts := make([]int, random.IntN(21))
			for j := range counts {
				if random.IntN(2) == 0 {
					counts[j] = 1
				} else {
					counts[j] = random.IntN(9) - 1
				}
			}
			addList(random.IntN(2) == 0, random.IntN(2) == 0, counts)
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_DOC_COMMENT_BLOCK_HELPERS_ROWS"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}

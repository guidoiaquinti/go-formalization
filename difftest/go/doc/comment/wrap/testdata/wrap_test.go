package comment

import (
	"bufio"
	"fmt"
	"math/rand/v2"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"
)

type goleanWrapScore struct{ overflow, looseness int }

func (s goleanWrapScore) plus(t goleanWrapScore) goleanWrapScore {
	return goleanWrapScore{s.overflow + t.overflow, s.looseness + t.looseness}
}

func (s goleanWrapScore) less(t goleanWrapScore) bool {
	return s.overflow < t.overflow || (s.overflow == t.overflow && s.looseness < t.looseness)
}

func goleanWrapLine(length, width int, word string, last bool) goleanWrapScore {
	penalty := 64
	if strings.ContainsRune(".,:;", rune(word[len(word)-1])) {
		penalty = 0
	}
	spaces := width - length
	if spaces < 0 {
		return goleanWrapScore{spaces * spaces, penalty}
	}
	if last {
		return goleanWrapScore{}
	}
	return goleanWrapScore{0, spaces*spaces + penalty}
}

// goleanWrapMinimum considers every predecessor, independent of the
// native deque or bridge search. Tied optimum break sequences can differ.
func goleanWrapMinimum(words []string, width int) goleanWrapScore {
	scores := make([]goleanWrapScore, len(words)+1)
	for end := 1; end <= len(words); end++ {
		length := -1
		best := goleanWrapScore{1 << 29, 0}
		for left := end - 1; left >= 0; left-- {
			length += 1 + utf8.RuneCountInString(words[left])
			score := scores[left].plus(goleanWrapLine(length, width, words[end-1], end == len(words)))
			if score.less(best) {
				best = score
			}
		}
		scores[end] = best
	}
	return scores[len(words)]
}

func TestGoLeanDocCommentWrap(t *testing.T) {
	file, err := os.Create(os.Getenv("GOLEAN_DOC_COMMENT_WRAP_ROWS"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	out := bufio.NewWriter(file)
	emit := func(words []string, width int) {
		t.Helper()
		if len(words) == 0 {
			panicked := func() (panicked bool) {
				defer func() { panicked = recover() != nil }()
				wrap(words, width)
				return false
			}()
			if !panicked {
				t.Fatal("empty words did not panic")
			}
			fmt.Fprintf(out, "%d~panic\n", width)
			return
		}
		result := wrap(words, width)
		if len(result) == 0 || result[0] != 0 || result[len(result)-1] != len(words) ||
			!slices.IsSorted(result) {
			t.Fatalf("wrap(%q, %d) returned invalid break sequence %v", words, width, result)
		}
		var actual goleanWrapScore
		for i := 1; i < len(result); i++ {
			left, right := result[i-1], result[i]
			if left >= right {
				t.Fatalf("wrap(%q, %d) returned empty line via %v", words, width, result)
			}
			length := right - left - 1
			for _, word := range words[left:right] {
				length += utf8.RuneCountInString(word)
			}
			actual = actual.plus(goleanWrapLine(length, width, words[right-1], right == len(words)))
		}
		if optimum := goleanWrapMinimum(words, width); actual != optimum {
			t.Fatalf("wrap(%q, %d) produced %v (score %+v), want optimum %+v", words, width, result, actual, optimum)
		}
		fmt.Fprint(out, width)
		for _, word := range words {
			fmt.Fprintf(out, " %d", len(word))
			for i := range len(word) {
				fmt.Fprintf(out, " %d", word[i])
			}
		}
		parts := make([]string, len(result))
		for i, cut := range result {
			parts[i] = strconv.Itoa(cut)
		}
		fmt.Fprintf(out, "~%s\n", strings.Join(parts, ","))
	}
	for _, fixture := range []struct {
		w []string
		n int
	}{
		{nil, 80}, {[]string{}, 1}, {[]string{"word"}, 1},
		{[]string{"alpha", "beta"}, 10}, {[]string{"alpha", "beta"}, 9},
		{[]string{"a", "b", "c"}, 2}, {[]string{"short.", "middle", "longer"}, 12},
		{[]string{"〇", "é", "🙂"}, 3}, {[]string{"overlong", "a", "b"}, 2},
		{[]string{"x", "overlong", "y"}, 3}, {[]string{"a", "b", "overlong"}, 2},
		{[]string{"a.", "b,", "c:", "d;", "e?"}, 5},
		{[]string{"a", strings.Repeat("x", 400), "b"}, 80},
		{[]string{"one", "two", "three", "four", "five", "six"}, 11},
	} {
		emit(fixture.w, fixture.n)
	}
	vocabulary := []string{"a", "Go", "documentation", "word.", "middle", "final,",
		"go/doc", "line:", "ending;", "stop?", "é", "東京", "🙂", "café", "longword",
		"extraordinarily-long-word", "writer", "algorithm", "wrapped", "δέλτα"}
	for _, seed := range []uint64{17, 2718, 65537} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			words := make([]string, random.IntN(24))
			for i := range words {
				words[i] = vocabulary[random.IntN(len(vocabulary))]
			}
			emit(words, 1+random.IntN(96))
		}
	}
	if err := out.Flush(); err != nil {
		t.Fatal(err)
	}
}

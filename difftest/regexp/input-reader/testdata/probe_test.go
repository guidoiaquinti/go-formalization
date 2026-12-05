package regexp

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

type scriptedRuneReply struct {
	value rune
	width int
	err   error
}

type scriptedRuneReader struct {
	replies []scriptedRuneReply
	calls   int
}

func (r *scriptedRuneReader) ReadRune() (rune, int, error) {
	r.calls++
	if len(r.replies) == 0 {
		return 0, 0, io.EOF
	}
	next := r.replies[0]
	r.replies = r.replies[1:]
	return next.value, next.width, next.err
}

func readerInputFlag(value bool) int {
	if value {
		return 1
	}
	return 0
}

func TestGoLeanRegexpInputReader(t *testing.T) {
	actual := inputReader{r: strings.NewReader("é")}
	if r, w := actual.step(0); r != 'é' || w != 2 || actual.pos != 2 {
		t.Fatal("UTF-8 reader did not advance by the rune byte width")
	}
	dir := os.Getenv("GOLEAN_REGEXP_INPUT_READER_DIR")
	input, err := os.ReadFile(filepath.Join(dir, "input"))
	if err != nil {
		t.Fatal(err)
	}
	errs := []error{nil, io.EOF, errors.New("fixture rune source error")}
	compiledKey := MustCompile("AB")
	var output strings.Builder
	for i, row := range strings.Split(strings.TrimSpace(string(input)), "\n") {
		fields := strings.Fields(row)
		number := func(n int) int {
			x, err := strconv.Atoi(fields[n])
			if err != nil {
				t.Fatalf("row %d: %v", i, err)
			}
			return x
		}
		source := &scriptedRuneReader{}
		for j := 5; j < 14; j += 3 {
			source.replies = append(source.replies, scriptedRuneReply{rune(number(j)), number(j + 1), errs[number(j+2)]})
		}
		state := &inputReader{r: source, pos: number(0), atEOT: number(1) == 1}
		receiver := state
		if number(14) == 1 {
			receiver = nil
		}
		var key *Regexp
		if number(15) == 0 {
			key = compiledKey
		}
		allowed, has := receiver.canCheckPrefix(), receiver.hasPrefix(key)
		index, context := receiver.index(key, number(2)), receiver.context(number(2))
		if allowed || has || index != -1 || context != 0 || source.calls != 0 {
			t.Fatalf("row %d: prefix or context accessor changed reader behavior", i)
		}
		fmt.Fprintf(&output, "%d %d %d %d", readerInputFlag(allowed), readerInputFlag(has), index, context)
		for j := 2; j < 5; j++ {
			position := number(j)
			before, wasEnd, calls := state.pos, state.atEOT, source.calls
			r, w := state.step(position)
			if !wasEnd && position != before && (source.calls != calls || r != endOfText || w != 0 || state.pos != before || state.atEOT) {
				t.Fatalf("row %d: wrong position read or modified live state", i)
			}
			fmt.Fprintf(&output, " | %d %d %d %d %d", r, w, state.pos, readerInputFlag(state.atEOT), source.calls)
		}
		output.WriteByte('\n')
	}
	if err := os.WriteFile(filepath.Join(dir, "output"), []byte(output.String()), 0600); err != nil {
		t.Fatal(err)
	}
}

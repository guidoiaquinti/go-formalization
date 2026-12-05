package doc

import (
	"bufio"
	"fmt"
	"go/ast"
	"go/token"
	"math/rand/v2"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

var goleanNoteStart = regexp.MustCompile(`^[/][/*][ \t]*[A-Z]{2,}\([^)]+\)`)

func runGoLeanNotes(action func()) (panicked bool) {
	defer func() { panicked = recover() != nil }()
	action()
	return false
}

// readNotesOracle finds starts independently, then uses the separately
// checked readNote declaration for the segments. A nil comment discards
// the last pending segment, but any earlier segment is already complete.
func readNotesOracle(r *reader, groups []*ast.CommentGroup) {
	for _, group := range groups {
		if group == nil {
			panic("nil group")
		}
		var starts []int
		bound := len(group.List)
		for index, comment := range group.List {
			if comment == nil {
				bound = index
				break
			}
			if goleanNoteStart.MatchString(comment.Text) {
				starts = append(starts, index)
			}
		}
		for i := 1; i < len(starts); i++ {
			r.readNote(group.List[starts[i-1]:starts[i]])
		}
		if bound != len(group.List) {
			panic("nil comment")
		}
		if len(starts) > 0 {
			r.readNote(group.List[starts[len(starts)-1]:])
		}
	}
}

func readNotesWire(raw string) string {
	stringsOfBytes := make([]string, len(raw))
	for i := range len(raw) {
		stringsOfBytes[i] = strconv.Itoa(int(raw[i]))
	}
	return strings.Join(stringsOfBytes, ",")
}

func snapshotGoLeanNotes(r *reader, panicked bool) string {
	status := "ok@"
	if panicked {
		status = "panic@"
	}
	if r == nil || r.notes == nil {
		return status + "nil"
	}
	keys := make([]string, 0, len(r.notes))
	for key := range r.notes {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	var buckets []string
	for _, key := range keys {
		var values []string
		for _, note := range r.notes[key] {
			values = append(values, fmt.Sprintf("%d:%d:%s:%s", note.Pos, note.End,
				readNotesWire(note.UID), readNotesWire(note.Body)))
		}
		buckets = append(buckets, readNotesWire(key)+"="+strings.Join(values, "|"))
	}
	return status + strings.Join(buckets, ";")
}

func newGoLeanNotes(present bool, store int) (*reader, map[string]*Note) {
	if !present {
		return nil, nil
	}
	r := new(reader)
	if store == 0 {
		return r, nil
	}
	r.notes = make(map[string][]*Note)
	existing := map[string]*Note{}
	if store == 2 {
		for _, marker := range []string{"BUG", "TODO"} {
			note := &Note{Pos: 1, End: 2}
			existing[marker] = note
			r.notes[marker] = []*Note{note}
		}
	}
	return r, existing
}

func TestGoLeanReadNotes(t *testing.T) {
	file, err := os.Create(os.Getenv("GOLEAN_DOC_READ_NOTES_ROWS"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	out := bufio.NewWriter(file)
	emit := func(groups []*ast.CommentGroup, present bool, store int) {
		t.Helper()
		expected, _ := newGoLeanNotes(present, store)
		wantPanic := runGoLeanNotes(func() { readNotesOracle(expected, groups) })
		want := snapshotGoLeanNotes(expected, wantPanic)
		r, prior := newGoLeanNotes(present, store)
		panicked := runGoLeanNotes(func() { r.readNotes(groups) })
		if got := snapshotGoLeanNotes(r, panicked); got != want {
			t.Fatalf("group profile %+v: got %q, want %q", groups, got, want)
		}
		for key, note := range prior {
			if len(r.notes[key]) == 0 || r.notes[key][0] != note || note.Pos != 1 || note.End != 2 || note.UID != "" || note.Body != "" {
				t.Fatalf("existing note for %q lost or mutated", key)
			}
		}
		flag := 0
		if present {
			flag = 1
		} else {
			store = 0
		}
		fmt.Fprintf(out, "%d %d", flag, store)
		writeBytes := func(raw string) {
			for i := range len(raw) {
				fmt.Fprintf(out, " %d", raw[i])
			}
		}
		for _, group := range groups {
			fmt.Fprint(out, " -8")
			if group == nil {
				fmt.Fprint(out, " -1")
				continue
			}
			for _, comment := range group.List {
				fmt.Fprint(out, " -7")
				if comment == nil {
					fmt.Fprint(out, " -1")
					continue
				}
				fmt.Fprintf(out, " %d %d", comment.Pos(), comment.End())
				writeBytes(comment.Text)
			}
		}
		fmt.Fprint(out, " -9")
		// Supply CommentGroup.Text independently for every valid
		// contiguous sublist, not only the expected note segments.
		for _, group := range groups {
			if group == nil {
				continue
			}
			for start, c := range group.List {
				if c == nil {
					continue
				}
				for end := start; end < len(group.List); end++ {
					last := group.List[end]
					if last == nil {
						break
					}
					slice := &ast.CommentGroup{List: group.List[start : end+1]}
					fmt.Fprintf(out, " -8 %d %d %d", c.Pos(), last.Pos(), last.End())
					writeBytes(slice.Text())
				}
			}
		}
		fmt.Fprintf(out, "~%s\n", want)
	}
	groups := func(input ...[]string) []*ast.CommentGroup {
		var groups []*ast.CommentGroup
		index := 0
		for _, row := range input {
			if row == nil {
				groups = append(groups, nil)
				continue
			}
			group := &ast.CommentGroup{}
			for _, text := range row {
				index++
				if text == "" {
					group.List = append(group.List, nil)
					continue
				}
				group.List = append(group.List, &ast.Comment{Slash: token.Pos(index*96 + 3), Text: text})
			}
			groups = append(groups, group)
		}
		return groups
	}
	emit(nil, false, 0)
	emit(groups(nil), true, 1)
	emit(groups([]string{}), true, 2)
	emit(groups([]string{"// prose", "// BUG(a) first", "// continuation", "// TODO(b) second"}), true, 2)
	emit(groups([]string{"// BUG(a) one"}, []string{"// continuation", "// BUG(b) two"}), true, 2)
	emit(groups([]string{"// BUG(a) one", "// TODO(b) lost", ""}), true, 2)
	emit(groups([]string{"// BUG(a) lost", "", "// TODO(b) skipped"}), true, 1)
	emit(groups([]string{"// BUG(a) first"}, nil, []string{"// TODO(b) skipped"}), true, 2)
	emit(groups([]string{"// BUG(a)"}), true, 0)
	emit(groups([]string{"// BUG(a) body"}), true, 0)
	emit(groups([]string{"// ordinary"}), false, 0)
	emit(groups([]string{"// BUG(a) body"}), false, 0)
	emit(groups([]string{"/* TODO(a) body */", "// BUG() empty UID", "// ZZ(a):   "}), true, 2)
	emit(groups([]string{"// BUG(\xff\x00):\t\xff", "// more", "// WARN(a) second"}), true, 2)
	comments := []string{"// ordinary", "// BUG(a): fix", "// TODO(b): text", "// BUG(c)", "// BUG() none",
		"// WARN(α): body", "// \tZZ(foo) bar", "// B(a) ignored", "//go:directive", "/* BUG(a): body */",
		"/* TODO(b) first\n more */", "//", "// text \t to clean", "// BUG(\xff) \xfe", ""}
	for _, seed := range []uint64{17, 2718, 65537} {
		r := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			records := make([][]string, r.IntN(5))
			for j := range records {
				if r.IntN(28) == 0 {
					continue
				}
				lines := make([]string, r.IntN(6))
				for k := range lines {
					lines[k] = comments[r.IntN(len(comments))]
				}
				records[j] = lines
			}
			emit(groups(records...), r.IntN(15) != 0, r.IntN(3))
		}
	}
	if err := out.Flush(); err != nil {
		t.Fatal(err)
	}
}

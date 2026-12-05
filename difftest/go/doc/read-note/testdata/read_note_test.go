package doc

import (
	"bufio"
	"fmt"
	"go/ast"
	"go/token"
	"math/rand/v2"
	"os"
	"strconv"
	"strings"
	"testing"
)

func readNotePanicked(action func()) (panicked bool) {
	defer func() { panicked = recover() != nil }()
	action()
	return false
}

func readNoteByteWire(text string) string {
	parts := make([]string, len(text))
	for i := range len(text) {
		parts[i] = strconv.Itoa(int(text[i]))
	}
	return strings.Join(parts, ",")
}

func TestGoLeanReadNote(t *testing.T) {
	file, err := os.Create(os.Getenv("GOLEAN_DOC_READ_NOTE_ROWS"))
	if err != nil {
		t.Fatal(err)
	}
	out := bufio.NewWriter(file)
	emit := func(list []*ast.Comment, present bool, store int) {
		t.Helper()
		var readerNode *reader
		var notes map[string][]*Note
		var existing map[string]*Note
		if present {
			readerNode = &reader{}
			if store != 0 {
				notes = make(map[string][]*Note)
				readerNode.notes = notes
			}
			if store == 2 {
				existing = map[string]*Note{"BUG": {Pos: 1, End: 2}, "TODO": {Pos: 1, End: 2}}
				for marker, entry := range existing {
					notes[marker] = []*Note{entry}
				}
			}
		}

		var text string
		textOK, hasSpan, receiver := 1, 0, 0
		if present {
			receiver = 1
		}
		if readNotePanicked(func() { text = (&ast.CommentGroup{List: list}).Text() }) {
			textOK = 0
		}
		var pos, end token.Pos
		if len(list) != 0 && list[0] != nil && list[len(list)-1] != nil {
			hasSpan = 1
			pos = list[0].Pos()
			end = list[len(list)-1].End()
		}
		panicObserved := readNotePanicked(func() { readerNode.readNote(list) })
		delta := "unchanged"
		for marker, prior := range existing {
			if len(notes[marker]) == 0 || notes[marker][0] != prior ||
				prior.Pos != 1 || prior.End != 2 || prior.UID != "" || prior.Body != "" {
				t.Fatalf("readNote changed the existing %q entry", marker)
			}
		}
		for marker, bucket := range notes {
			oldLen := 0
			if existing[marker] != nil {
				oldLen = 1
			}
			if len(bucket) == oldLen {
				continue
			}
			if panicObserved || delta != "unchanged" || len(bucket) != oldLen+1 || bucket[oldLen] == nil {
				t.Fatalf("unexpected note bucket update on comments %+v", list)
			}
			entry := bucket[oldLen]
			delta = fmt.Sprintf("%s:%d:%d:%d:%s:%s", readNoteByteWire(marker), len(bucket),
				entry.Pos, entry.End, readNoteByteWire(entry.UID), readNoteByteWire(entry.Body))
		}
		if panicObserved {
			delta = "panic"
		}
		fmt.Fprintf(out, "%d %d %d %d %d %d", receiver, store, textOK, hasSpan, pos, end)
		for i := range len(text) {
			fmt.Fprintf(out, " %d", text[i])
		}
		fmt.Fprintf(out, "~%s\n", delta)
	}
	comments := func(texts ...string) []*ast.Comment {
		list := make([]*ast.Comment, len(texts))
		for i, text := range texts {
			list[i] = &ast.Comment{Slash: token.Pos(3 + i*53), Text: text}
		}
		return list
	}

	emit(nil, false, 0)
	emit(comments(), true, 0)
	emit(comments("// ordinary"), false, 0)
	emit(comments("// BUG(uid): body"), false, 0)
	emit(comments("// BUG(uid): body"), true, 0)
	emit(comments("// BUG(uid): body"), true, 1)
	emit(comments("// BUG(uid): body", "// more"), true, 2)
	emit(comments("/*\tTODO(a\n b) two\t words\r\nnext */"), true, 2)
	emit(comments("// BUG() empty uid"), true, 2)
	emit(comments("// B(uid) short marker"), true, 2)
	emit(comments("// Bug(uid) lowercase"), true, 2)
	emit(comments("// prose", "// BUG(uid) later"), true, 2)
	emit(comments("// BUG(uid)"), true, 2)
	emit(comments("// TODO(\xff\x00):\t\xff\x00"), true, 2)
	emit(comments("// BUG(uid):: second colon"), true, 2)
	emit(comments("//go:directive", "// BUG(uid) accepted"), true, 2)
	emit([]*ast.Comment{{Slash: 6, Text: "// BUG(uid) body"}, nil}, true, 2)
	emit(comments("/"), true, 2)

	markers := []string{"BUG", "TODO", "XX", "A", "B2", "ÉÉ", "", "WARN", "ZZZ", " bug"}
	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		raw := func() string {
			data := make([]byte, rng.IntN(10))
			for i := range data {
				data[i] = byte(rng.Uint32())
			}
			return string(data)
		}
		for i := range 17_000 {
			marker := markers[rng.IntN(len(markers))]
			uid, body := raw(), raw()
			format := rng.IntN(6)
			var list []*ast.Comment
			switch format {
			case 0:
				list = comments("// "+marker+"("+uid+"): "+body, "// continuation "+raw())
			case 1:
				list = comments("/*\t" + marker + "(" + uid + ") " + body + "\n " + raw() + " */")
			case 2:
				list = comments("//\t" + marker + "(" + uid + ")" + body)
			case 3:
				list = comments("// " + marker + "(" + uid + body)
			case 4:
				list = comments("// "+raw(), "// "+marker+"("+uid+") :"+body)
			case 5:
				list = comments("// "+marker+"("+uid+"):\r\t ", "//")
			}
			for j, c := range list {
				c.Slash = token.Pos(1 + i*127 + j*57)
			}
			if rng.IntN(40) == 0 {
				list = append(list, nil)
			}
			present := rng.IntN(13) != 0
			store := 0
			if present {
				store = rng.IntN(3)
			}
			emit(list, present, store)
		}
	}
	if err := out.Flush(); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
}

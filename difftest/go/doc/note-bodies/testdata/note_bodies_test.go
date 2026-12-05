package doc

import (
	"bufio"
	"fmt"
	"math/rand/v2"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func observeNoteBodies(notes []*Note) (bodies []string, panicked bool) {
	defer func() { panicked = recover() != nil }()
	return noteBodies(notes), false
}

func TestGoLeanNoteBodies(t *testing.T) {
	file, err := os.Create(os.Getenv("GOLEAN_DOC_NOTE_BODIES_ROWS"))
	if err != nil {
		t.Fatal(err)
	}
	out := bufio.NewWriter(file)
	emit := func(notes []*Note) {
		t.Helper()
		var profile strings.Builder
		kind := 0
		if notes != nil {
			kind = 1
		}
		fmt.Fprint(&profile, kind)
		want := make([]string, len(notes))
		wantPanic := false
		for i, note := range notes {
			if note == nil {
				profile.WriteString(" -1")
				wantPanic = true
				continue
			}
			want[i] = note.Body
			fmt.Fprintf(&profile, " %d", len(note.Body))
			for j := range len(note.Body) {
				fmt.Fprintf(&profile, " %d", note.Body[j])
			}
		}

		before := slices.Clone(notes)
		got, panicked := observeNoteBodies(notes)
		if panicked != wantPanic || (!panicked && (!slices.Equal(got, want) ||
			(got == nil) != (len(notes) == 0))) {
			t.Fatalf("profile %s: got %q with panic %t, want %q with panic %t",
				profile.String(), got, panicked, want, wantPanic)
		}
		if !slices.Equal(before, notes) {
			t.Fatal("noteBodies modified the input pointers")
		}
		for i, note := range notes {
			if note != nil && note.Body != want[i] {
				t.Fatal("noteBodies modified a source body")
			}
		}
		switch {
		case wantPanic:
			fmt.Fprintf(out, "%s~panic\n", profile.String())
		case len(notes) == 0:
			fmt.Fprintf(out, "%s~nil\n", profile.String())
		default:
			wire := make([]string, len(want))
			for i, body := range want {
				raw := make([]string, len(body))
				for j := range len(body) {
					raw[j] = strconv.Itoa(int(body[j]))
				}
				wire[i] = strconv.Itoa(len(body)) + ":" + strings.Join(raw, ",")
			}
			fmt.Fprintf(out, "%s~%s\n", profile.String(), strings.Join(wire, "|"))
		}
	}
	raw := &Note{UID: "meta", Body: " \r\n\xff\x00\t"}
	empty := &Note{UID: "ignored", Body: ""}
	for _, notes := range [][]*Note{
		nil, {}, {empty}, {raw}, {raw, empty, raw}, {nil}, {nil, raw}, {raw, nil}, {raw, nil, empty},
	} {
		emit(notes)
	}
	for i := range 256 {
		emit([]*Note{{Body: string([]byte{byte(i)})}})
	}
	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for range 17_000 {
			notes := make([]*Note, rng.IntN(10))
			for i := range notes {
				if rng.IntN(11) == 0 {
					continue
				}
				body := make([]byte, rng.IntN(25))
				for j := range body {
					body[j] = byte(rng.Uint32())
				}
				notes[i] = &Note{UID: "ignored", Body: string(body)}
			}
			emit(notes)
		}
	}
	if err := out.Flush(); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
}

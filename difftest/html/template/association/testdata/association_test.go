package template

import (
	"encoding/gob"
	"errors"
	"fmt"
	"io"
	"os"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
)

type associationOperation struct{ Code, Owner, A, B int }
type associationScenario struct {
	Steps []associationOperation
	Want  string
}

var associationNames = []string{"", "main", "x", "œ", "a b", "\x00\xff"}
var associationDelimiters = []string{"", "[[", "]]", "<", ">", "☀"}

func mustAssociation(owner *Template, code int) (result *Template, panicCode int) {
	var err error
	if code != 0 {
		err = errors.New("must sentinel")
	}
	defer func() {
		if recovered := recover(); recovered != nil {
			if recovered != err {
				panic(recovered)
			}
			panicCode = code
		}
	}()
	result = Must(owner, err)
	return result, 0
}

func describeAssociation(t *testing.T, ids map[*Template]int, tmpl *Template) string {
	t.Helper()
	if tmpl == nil {
		return "nil"
	}
	// Reflect only the raw delimiter strings, without depending on parsing.
	text := reflect.ValueOf(tmpl.text).Elem()
	left := slices.Index(associationDelimiters, text.FieldByName("leftDelim").String())
	right := slices.Index(associationDelimiters, text.FieldByName("rightDelim").String())
	name := slices.Index(associationNames, tmpl.Name())
	snapshot := tmpl.Templates()
	members := make([]int, 0, len(snapshot))
	for _, member := range snapshot {
		if tmpl.Lookup(member.Name()) != member || ids[member] == 0 {
			t.Fatal("association contains an unknown template or a mismatched name")
		}
		members = append(members, ids[member])
	}
	if len(snapshot) > 0 {
		snapshot[0] = nil
		if slices.Contains(tmpl.Templates(), (*Template)(nil)) {
			t.Fatal("mutating a returned snapshot changed the association")
		}
	}
	slices.Sort(members)
	memberText := make([]string, 0, len(members))
	for _, id := range members {
		memberText = append(memberText, strconv.Itoa(id))
	}
	return fmt.Sprintf("%d,%d,%d,%d;%s", ids[tmpl], name, left, right, strings.Join(memberText, ","))
}

func associationTrace(t *testing.T, steps []associationOperation) string {
	t.Helper()
	instances := []*Template{nil}
	ids := make(map[*Template]int)
	nextNamespace := 1
	save := func(tmpl *Template) string {
		if tmpl == nil || ids[tmpl] != 0 {
			t.Fatal("constructor failed to return a fresh identity")
		}
		ids[tmpl] = len(instances)
		instances = append(instances, tmpl)
		return describeAssociation(t, ids, tmpl)
	}
	saveReplacement := func(previous, tmpl *Template) string {
		if previous != nil {
			detached := previous.Lookup(previous.Name())
			if detached == nil || ids[detached] != 0 {
				t.Fatal("replacement did not detach the old template into a new namespace")
			}
			ids[detached] = 1000 + nextNamespace
			nextNamespace++
		}
		return save(tmpl)
	}
	var trace []string
	for _, op := range steps {
		owner := instances[op.Owner]
		name := associationNames[op.A]
		output := ""
		switch op.Code {
		case 0:
			output = save(New(name))
			nextNamespace++
		case 1:
			output = saveReplacement(owner.Lookup(name), owner.New(name))
		case 2:
			output = saveReplacement(owner.Lookup(name), owner.new(name))
		case 3:
			if got := owner.Delims(associationDelimiters[op.A], associationDelimiters[op.B]); got != owner {
				t.Fatal("Delims changed receiver identity")
			}
			output = describeAssociation(t, ids, owner)
		case 4:
			output = describeAssociation(t, ids, owner.Lookup(name))
		case 5:
			output = describeAssociation(t, ids, owner)
		case 6:
			if err := owner.checkCanParse(); err != nil {
				output = err.Error()
			}
		case 7:
			owner.nameSpace.escaped = true
		case 8:
			result, panicCode := mustAssociation(owner, op.A)
			if panicCode != 0 {
				output = fmt.Sprintf("panic%d", panicCode)
			} else {
				output = describeAssociation(t, ids, result)
			}
		}
		trace = append(trace, output)
	}
	return strings.Join(trace, "|")
}

func TestGoLeanTemplateAssociation(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_HTML_TEMPLATE_ASSOCIATION"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	decoder := gob.NewDecoder(file)
	for i := 0; ; i++ {
		var c associationScenario
		if err := decoder.Decode(&c); err != nil {
			if err == io.EOF {
				t.Logf("%d association traces", i)
				return
			}
			t.Fatal(err)
		}
		if got := associationTrace(t, c.Steps); got != c.Want {
			t.Fatalf("case %d %+v: Go got %q, Lean predicted %q", i, c.Steps, got, c.Want)
		}
	}
}

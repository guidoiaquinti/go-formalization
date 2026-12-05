package comment

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"testing"
	"unicode"
)

type paragraphProfile struct {
	receiver, doc, lookup, preset bool
	lines                         []string
}

type paragraphFixture struct {
	parser *parseDoc
	ids    map[*LinkDef]int
}

func makeParagraphFixture(p paragraphProfile) paragraphFixture {
	f := paragraphFixture{ids: make(map[*LinkDef]int)}
	if !p.receiver {
		return f
	}
	existing := &LinkDef{Text: "existing", URL: "https://existing.example", Used: true}
	archived := &LinkDef{Text: "archived", URL: "https://archived.example"}
	external := &LinkDef{Text: "external", URL: "https://external.example", Used: true}
	f.ids[existing], f.ids[archived], f.ids[external] = 0, 1, 2
	f.parser = &parseDoc{}
	if p.doc {
		f.parser.Doc = &Doc{}
		if p.preset {
			f.parser.Links = []*LinkDef{existing, archived}
		}
	}
	if p.lookup {
		f.parser.links = make(map[string]*LinkDef)
		if p.preset {
			f.parser.links["existing"] = existing
			f.parser.links["external"] = external
			f.parser.links["nil"] = nil
		}
	}
	return f
}

func paragraphWire(data string) string {
	var out strings.Builder
	out.WriteByte('x')
	for i := range len(data) {
		out.WriteByte(',')
		out.WriteString(strconv.Itoa(int(data[i])))
	}
	return out.String()
}

func showParagraphDefinition(def *LinkDef) string {
	if def == nil {
		return "none"
	}
	return paragraphWire(def.Text) + ":" + paragraphWire(def.URL) + ":" + strconv.FormatBool(def.Used)
}

func showParagraphState(f paragraphFixture) string {
	if f.parser == nil {
		return "no-receiver"
	}
	showRef := func(def *LinkDef) string {
		if def == nil {
			return "nil"
		}
		id, ok := f.ids[def]
		if !ok {
			id = -1
		}
		return fmt.Sprintf("%d:%s", id, showParagraphDefinition(def))
	}
	doc := "no-doc"
	if f.parser.Doc != nil {
		doc = "doc"
		next := 3
		for _, def := range f.parser.Links {
			if _, seen := f.ids[def]; !seen {
				f.ids[def] = next
				next++
			}
			doc += ";" + showRef(def)
		}
	}
	lookup := "no-map"
	if f.parser.links != nil {
		lookup = "map"
		var entries []string
		for key, def := range f.parser.links {
			entries = append(entries, paragraphWire(key)+"="+showRef(def))
		}
		sort.Strings(entries)
		for _, entry := range entries {
			lookup += ";" + entry
		}
	}
	return doc + " " + lookup
}

var paragraphPattern = regexp.MustCompile(`(?s)^\[(.*?)\]:[ \t](.+)$`)
var paragraphScheme = regexp.MustCompile(`^(?:file|ftp|gopher|http|https|mailto|nntp)://`)

func referenceLink(line string) *LinkDef {
	match := paragraphPattern.FindStringSubmatch(line)
	if match == nil {
		return nil
	}
	// The shortest label always ends at the first literal delimiter,
	// even if a later delimiter would satisfy the indentation rule.
	last := strings.Index(line, "]:")
	if last != len(match[1])+1 {
		return nil
	}
	url := strings.TrimFunc(match[2], unicode.IsSpace)
	if !paragraphScheme.MatchString(url) {
		return nil
	}
	return &LinkDef{Text: match[1], URL: url}
}

func referenceParagraph(f paragraphFixture, lines []string, defs []*LinkDef) string {
	for _, def := range defs {
		if def == nil {
			return "plain:" + paragraphWire(strings.Join(lines, "\n"))
		}
	}
	if len(defs) == 0 {
		return "definitions"
	}
	if f.parser == nil || f.parser.Doc == nil {
		return "panic"
	}
	if f.parser.links == nil {
		f.parser.Links = append(f.parser.Links, defs[0])
		return "panic"
	}
	f.parser.Links = append(f.parser.Links, defs...)
	// Work backward so the earliest previously missing definition wins.
	original := make(map[string]bool)
	for key, def := range f.parser.links {
		original[key] = def != nil
	}
	for i := len(defs) - 1; i >= 0; i-- {
		if def := defs[i]; !original[def.Text] {
			f.parser.links[def.Text] = def
		}
	}
	return "definitions"
}

func actualParagraph(t *testing.T, parser *parseDoc, lines []string) (result string) {
	t.Helper()
	defer func() {
		if problem := recover(); problem != nil {
			if _, ok := problem.(runtime.Error); !ok {
				t.Fatalf("unexpected panic %T: %v", problem, problem)
			}
			result = "panic"
		}
	}()
	value := parser.paragraph(lines)
	if value == nil {
		return "definitions"
	}
	p, ok := value.(*Paragraph)
	if !ok || p == nil || len(p.Text) != 1 {
		t.Fatalf("paragraph(%q) gave unexpected block %#v", lines, value)
	}
	s, ok := p.Text[0].(Plain)
	if !ok {
		t.Fatalf("paragraph(%q) gave unexpected text %#v", lines, p.Text[0])
	}
	return "plain:" + paragraphWire(string(s))
}

func TestGoLeanParagraph(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_DOC_PARAGRAPH_ROWS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	writer := bufio.NewWriter(f)
	emit := func(p paragraphProfile) {
		t.Helper()
		var got, want []string
		defs := make([]*LinkDef, 0, len(p.lines))
		input := []string{fmt.Sprint(boolNumber(p.receiver)), fmt.Sprint(boolNumber(p.doc)),
			fmt.Sprint(boolNumber(p.lookup)), fmt.Sprint(boolNumber(p.preset))}
		for _, line := range p.lines {
			def, ok := parseLink(line)
			if ok != (def != nil) {
				t.Fatalf("parseLink(%q) gave inconsistent result (%#v, %t)", line, def, ok)
			}
			spec := referenceLink(line)
			defs = append(defs, spec)
			got = append(got, showParagraphDefinition(def))
			want = append(want, showParagraphDefinition(spec))
			input = append(input, paragraphWire(line))
		}
		native, spec := makeParagraphFixture(p), makeParagraphFixture(p)
		nativeOutcome := actualParagraph(t, native.parser, p.lines)
		specOutcome := referenceParagraph(spec, p.lines, defs)
		got = append([]string{nativeOutcome, showParagraphState(native)}, got...)
		want = append([]string{specOutcome, showParagraphState(spec)}, want...)
		if strings.Join(got, " ") != strings.Join(want, " ") {
			t.Fatalf("profile %+v: Go got %q, want %q", p, got, want)
		}
		if _, err := fmt.Fprintf(writer, "%s|%s\n", strings.Join(input, " "), strings.Join(want, " ")); err != nil {
			t.Fatal(err)
		}
	}
	lines := [][]string{
		{}, {""}, {"Ordinary paragraph", "second line"}, {"[one]: https://example.test/a"},
		{"[one]: https://example.test/a", "not a link", "[two]: https://example.test/b"},
		{"[existing]: https://example.test/new", "[nil]: https://example.test/first",
			"[nil]: https://example.test/later", "[archived]: https://example.test/archive", "[external]: https://example.test/other"},
		{"[]: https://example.test/empty"}, {"[A]:https://example.test/"}, {"[A]: \u00a0https://example.test/ \u3000"},
		{"[A]:\u00a0https://example.test/"}, {" [A]: https://example.test/"}, {"[A]: "}, {"[A]:"},
		{"[A]: HTTPS://example.test/"}, {"[A]: unknown://example.test/"}, {"[A]: https://"},
		{"[A]:x ignored ]: https://example.test/"}, {"[A]:\tfile:///guide"}, {"[A]: https://example.test/a b"},
	}
	for bits := range 16 {
		for _, batch := range lines {
			emit(paragraphProfile{bits&1 != 0, bits&2 != 0, bits&4 != 0, bits&8 != 0, batch})
		}
	}

	seeds := []int64{17, 2718, 65537}
	for sample, seed := range seeds {
		rng := rand.New(rand.NewSource(seed))
		pick := func(values []string) string { return values[rng.Intn(len(values))] }
		for range 50000*(sample+1)/len(seeds) - 50000*sample/len(seeds) {
			p := paragraphProfile{rng.Intn(8) != 0, rng.Intn(8) != 0, rng.Intn(8) != 0, rng.Intn(2) == 0,
				make([]string, rng.Intn(6))}
			for i := range p.lines {
				label := pick([]string{"existing", "archived", "external", "nil", "Guide", "école", "", "Two words"})
				url := pick([]string{"https", "http", "file", "ftp", "gopher", "nntp", "mailto", "HTTPS", "unknown"}) +
					"://" + pick([]string{"example.test", "example.test/guide", "example.test/α", "", "example.test/a b"})
				p.lines[i] = "[" + label + "]:" + pick([]string{" ", " ", "\t", " \u00a0", "", "\u2003"}) + url +
					pick([]string{"", "", " \t", "\u3000"})
				if rng.Intn(8) == 0 {
					p.lines[i] = pick([]string{"ordinary text", "", "[Guide]", "[Guide]: \t", "See the guide."})
				}
			}
			emit(p)
		}
	}
	if err := writer.Flush(); err != nil {
		t.Fatal(err)
	}
}

func boolNumber(b bool) int {
	if b {
		return 1
	}
	return 0
}

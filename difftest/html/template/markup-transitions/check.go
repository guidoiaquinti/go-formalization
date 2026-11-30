package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"
	"regexp"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type contextFixture struct {
	State, Delim, URL, JS, Attr, Element, Err, Node, Depth int
}
type fixture struct {
	Context     contextFixture
	Input, Want string
}

const ws = " \t\n\f\r"
const tagGrammar = "[A-Za-z](?:[A-Za-z0-9]|[:-][A-Za-z0-9])*"

var textToken = regexp.MustCompile("<(?:!--|/?" + tagGrammar + ")")
var attrEnd = regexp.MustCompile("[ \t\n\f\r=>'\"<]")
var metaURL = regexp.MustCompile("(?i)url[ \t\n\f\r]*=")
var elementNames = []string{"", "script", "style", "textarea", "title", "meta"}
var states = strings.Fields("stateText stateTag stateAttrName stateAfterName stateBeforeValue stateHTMLCmt stateRCDATA stateAttr stateURL stateSrcset stateJS stateJSDqStr stateJSSqStr stateJSTmplLit stateJSRegexp stateJSBlockCmt stateJSLineCmt stateJSHTMLOpenCmt stateJSHTMLCloseCmt stateCSS stateCSSDqStr stateCSSSqStr stateCSSDqURL stateCSSSqURL stateCSSURL stateCSSBlockCmt stateCSSLineCmt stateError stateMetaContent stateMetaContentURL stateDead")

func stateName(s int) string {
	if s < len(states) {
		return states[s]
	}
	return fmt.Sprintf("state(%d)", s)
}

func wire(data string) string {
	fields := make([]string, len(data))
	for i := range len(data) {
		fields[i] = strconv.Itoa(int(data[i]))
	}
	return strings.Join(fields, ",")
}

func empty() contextFixture { return contextFixture{Depth: -1} }

func receipt(c contextFixture, n int, msg string) string {
	depth := "-"
	if c.Depth == 0 {
		depth = "x"
	}
	if c.Depth > 0 {
		depth = fmt.Sprintf("x%d,%d", c.Depth, -c.Depth)
	}
	return fmt.Sprintf("%d,%d,%d,%d,%d,%d,%d,%d,%d:%s:%s", c.State, c.Delim, c.URL, c.JS, c.Attr, c.Element, c.Err, c.Node, n, depth, wire(msg))
}

func classified(element int, name string) int {
	name = strings.ToLower(name)
	if element == 1 && name == "type" {
		return 2
	}
	if element == 5 && name == "content" {
		return 6
	}
	if strings.HasPrefix(name, "data-") {
		name = name[5:]
	} else if pre, local, ok := strings.Cut(name, ":"); ok {
		if pre == "xmlns" {
			return 4
		}
		name = local
	}
	switch name {
	case "style":
		return 3
	case "srcset":
		return 5
	case "srcdoc", "srclang":
		return 0
	}
	if strings.HasPrefix(name, "on") {
		return 1
	}
	const urls = "action archive background cite classid codebase data formaction href icon longdesc manifest poster profile src usemap xmlns"
	for _, n := range strings.Fields(urls) {
		if name == n {
			return 4
		}
	}
	for _, s := range []string{"src", "uri", "url"} {
		if strings.Contains(name, s) {
			return 4
		}
	}
	return 0
}

func readAttr(s string, start int) (int, string) {
	rel := attrEnd.FindStringIndex(s[start:])
	if rel == nil {
		return len(s), ""
	}
	i := start + rel[0]
	if !strings.ContainsRune("'\"<", rune(s[i])) {
		return i, ""
	}
	end, n := len(s), 0
	for j := range s {
		if n == 32 {
			end = j
			break
		}
		n++
	}
	return -1, strconv.Quote(s[i:i+1]) + " in attribute name: " + strconv.Quote(s[:end])
}

func specialEnd(s, tag string) int {
	for i := 0; i+2+len(tag) < len(s); i++ {
		candidate := s[i:]
		if strings.HasPrefix(candidate, "</") && strings.EqualFold(candidate[2:2+len(tag)], tag) &&
			strings.IndexByte("> \t\n\f/", candidate[2+len(tag)]) >= 0 {
			return i
		}
	}
	return -1
}

func expected(r fixture) string {
	s, c := r.Input, r.Context
	keep := receipt(c, len(s), "")
	var results []string
	plain := keep
	if match := textToken.FindStringIndex(s); match != nil {
		ns := empty()
		raw := s[match[0]+1 : match[1]]
		if raw == "!--" {
			ns.State = 5
		} else {
			ns.State = 1
			if raw[0] != '/' {
				for i, name := range elementNames {
					if strings.EqualFold(raw, name) {
						ns.Element = i
						break
					}
				}
			}
		}
		plain = receipt(ns, match[1], "")
	}
	results = append(results, plain)
	failure := func(reason string) string {
		ns := empty()
		ns.State, ns.Err = 27, 2
		return receipt(ns, len(s), reason)
	}
	start := len(s) - len(strings.TrimLeft(s, ws))
	tag, before, after := keep, keep, keep
	if start < len(s) {
		if s[start] == '>' {
			if c.Element >= len(elementNames) {
				tag = "panic:bounds"
			} else {
				ns := empty()
				ns.State, ns.Element = []int{0, 10, 19, 6, 6, 0}[c.Element], c.Element
				if c.Element == 5 {
					ns.Element = 0
				}
				tag = receipt(ns, start+1, "")
			}
		} else {
			i, diagnostic := readAttr(s, start)
			switch {
			case diagnostic != "":
				tag = failure(diagnostic)
			case i == start:
				tag = failure("expected space, attr name, or end of tag, but got " + strconv.Quote(s[start:]))
			default:
				ns := empty()
				ns.State, ns.Attr, ns.Element = 3, classified(c.Element, s[start:i]), c.Element
				if i == len(s) {
					ns.State = 2
				}
				tag = receipt(ns, i, "")
			}
		}
		ns, i := c, start
		ns.State = 1
		if s[start] == '=' {
			ns.State = 4
			i++
		}
		after = receipt(ns, i, "")
		if c.Attr > 6 {
			before = "panic:bounds"
		} else {
			ns, i = c, start
			ns.State, ns.Delim = []int{7, 10, 7, 19, 8, 9, 28}[c.Attr], 3
			switch s[start] {
			case '\'':
				ns.Delim = 2
				i++
			case '"':
				ns.Delim = 1
				i++
			}
			before = receipt(ns, i, "")
		}
	}
	part := keep
	if i, msg := readAttr(s, 0); msg != "" {
		part = failure(msg)
	} else if i != len(s) {
		ns := c
		ns.State = 3
		part = receipt(ns, i, "")
	}
	htmlComment := keep
	if i := strings.Index(s, "-->"); i >= 0 {
		htmlComment = receipt(empty(), i+3, "")
	}
	special := keep
	if c.Element != 0 && !(c.Element == 1 && (c.State == 5 || c.State >= 11 && c.State <= 18 || c.State == 25 || c.State == 26)) {
		if c.Element >= len(elementNames) {
			special = "panic:bounds"
		} else {
			tag := elementNames[c.Element]
			if c.Element == 5 {
				tag = ""
			}
			if i := specialEnd(s, tag); i >= 0 {
				special = receipt(empty(), i, "")
			}
		}
	}
	u := c
	switch {
	case strings.ContainsAny(s, "#?"):
		u.URL = 2
	case c.URL == 0 && start < len(s):
		u.URL = 1
	}
	block := keep
	if i := strings.Index(s, "*/"); i >= 0 {
		ns := c
		switch c.State {
		case 15:
			ns.State = 10
			block = receipt(ns, i+2, "")
		case 25:
			ns.State = 19
			block = receipt(ns, i+2, "")
		default:
			block = "panic:" + stateName(c.State)
		}
	}
	line := "panic:" + stateName(c.State)
	markers, next := "", 0
	switch c.State {
	case 16, 17, 18:
		markers, next = "\n\r\u2028\u2029", 10
	case 26:
		markers, next = "\n\f\r", 19
	}
	if markers != "" {
		line = keep
		if i := strings.IndexAny(s, markers); i >= 0 {
			ns := c
			ns.State = next
			line = receipt(ns, i, "")
		}
	}
	meta, metaEnd := keep, keep
	if i := metaURL.FindStringIndex(s); i != nil {
		ns := c
		ns.State = 29
		meta = receipt(ns, i[1], "")
	}
	if i := strings.IndexByte(s, ';'); i >= 0 {
		ns := c
		ns.State = 28
		metaEnd = receipt(ns, i+1, "")
	}
	results = append(results, tag, part, after, before, htmlComment, special, keep, receipt(u, len(s), ""), block, line, keep, meta, metaEnd)
	return strings.Join(results, "|")
}

func main() {
	rows := []fixture{
		{Context: contextFixture{Element: 5, Depth: -1}, Input: ">"},
		{Context: contextFixture{State: 16, Depth: -1}, Input: "\u2028"},
		{Context: empty(), Input: "="},
	}
	forms := []string{"", " ", "\t\n\f\r", " <", "<a", "<<a", "</a", "<SCRIPT ", "</SCRIPT ", "<!--", "a--->", "a-->",
		"<:a", "<a-", "x<a-b", " </meta>", "  >", " =", "\"a", "'a", "  x", "URL  =", "noturl=", "url", "url\r=", "url:=",
		"\u2028", "x\u2029", "a\f", "a\r", "*/", "a*/tail", "abc#def", "a;b", "a?b", " " + strings.Repeat("界", 33) + "<",
		" \xff<", "srcdoc", "srcset", "data-a-url", "Key-URL ", " xmlns:name=", " tyPE= ", "CONTENT=\"", "</ /", "</\r", "</script\r</script>"}
	for state := range 256 {
		for i, s := range forms {
			c := contextFixture{State: state, Delim: i % 4, URL: i % 5, JS: i % 4, Attr: (i + state) % 9, Element: (i + state) % 8, Err: i % 2, Node: state % 2, Depth: i%4 - 1}
			rows = append(rows, fixture{Context: c, Input: s})
		}
	}
	boundaries := len(rows)
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for i := range 20_000 {
			data := make([]byte, random.Intn(44))
			_, err := random.Read(data)
			must(err)
			input := string(data)
			switch i % 5 {
			case 0:
				input += forms[random.Intn(len(forms))]
			case 1:
				input = forms[random.Intn(len(forms))] + input
			case 2:
				input = " \t" + input
			}
			c := contextFixture{State: random.Intn(32), Delim: random.Intn(4), URL: random.Intn(5), JS: random.Intn(4),
				Attr: random.Intn(10), Element: random.Intn(9), Err: random.Intn(2), Node: random.Intn(2), Depth: random.Intn(8) - 1}
			rows = append(rows, fixture{Context: c, Input: input})
		}
	}
	var input bytes.Buffer
	for _, r := range rows {
		c := r.Context
		fmt.Fprintf(&input, "%d %d %d %d %d %d %d %d %d", c.State, c.Delim, c.URL, c.JS, c.Attr, c.Element, c.Err, c.Node, c.Depth)
		for i := range len(r.Input) {
			fmt.Fprint(&input, " ", r.Input[i])
		}
		input.WriteByte('\n')
	}
	file, err := os.CreateTemp("", "golean-html-markup-transitions")
	must(err)
	defer os.Remove(file.Name())
	defer file.Close()
	enc := gob.NewEncoder(file)
	for i, lean := range check.LeanRows("godiff-html-template-markup-transitions", len(rows), &input) {
		row := rows[i]
		row.Want = expected(row)
		if lean != row.Want {
			log.Fatalf("row %d %+v: Lean %q", i, row, lean)
		}
		must(enc.Encode(row))
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_HTML_MARKUP_TRANSITIONS", file.Name()))
	must(check.TestInPackage("html/template", "TestGoLeanMarkupTransitions",
		"difftest/html/template/markup-transitions/testdata/markup_transitions_test.go"))
	fmt.Printf("%d HTML transition cases agree, including %d boundaries and seeds 17, 2718, 65537\n", len(rows), boundaries)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

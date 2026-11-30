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

type fixture struct {
	Byte             byte
	Offset           int
	Input, Tag, Want string
}

const letters = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"
const digits = "0123456789"
const space = " \t\n\f\r"
const urlNames = "action archive background cite classid codebase data formaction href icon longdesc manifest poster profile src usemap xmlns"
const unsafeNames = "accept-charset async challenge charset content crossorigin defer enctype form formenctype formmethod formnovalidate http-equiv keytype language method novalidate pattern rel sandbox type value"
const plainNames = "accept alt autocomplete autofocus autoplay border checked class cols colspan contenteditable contextmenu controls coords datetime default dir dirname disabled draggable dropzone for formtarget headers height hidden high hreflang id ismap kind label lang list loop low max maxlength media mediagroup min multiple name open optimum placeholder preload pubdate radiogroup readonly required reversed rows rowspan spellcheck scope scoped seamless selected shape size sizes span srclang start step tabindex target title width wrap"

var tagPattern = regexp.MustCompile("^[A-Za-z](?:[A-Za-z0-9]|[:-][A-Za-z0-9])*")
var whitespace = regexp.MustCompile("^[" + space + "]*")
var attrStop = regexp.MustCompile("[ \t\n\f\r=>'\"<]")
var elements = map[string]int{"script": 1, "style": 2, "textarea": 3, "title": 4, "meta": 5}

func wire(data string) string {
	fields := make([]string, len(data))
	for i := range len(data) {
		fields[i] = strconv.Itoa(int(data[i]))
	}
	return strings.Join(fields, ",")
}

func runePrefix(input string, n int) string {
	for i := range input {
		if n == 0 {
			return input[:i]
		}
		n--
	}
	return input
}

func plainOrClass(input string) int {
	name := input
	if strings.HasPrefix(name, "data-") {
		name = strings.TrimPrefix(name, "data-")
	} else if namespace, local, has := strings.Cut(name, ":"); has {
		if namespace == "xmlns" {
			return 6
		}
		name = local
	}
	switch name {
	case "style":
		return 1
	case "srcdoc":
		return 2
	case "srcset":
		return 7
	case "srclang":
		return 0
	}
	for _, test := range []struct {
		names string
		kind  int
	}{{urlNames, 6}, {unsafeNames, 8}} {
		for _, member := range strings.Fields(test.names) {
			if name == member {
				return test.kind
			}
		}
	}
	if strings.HasPrefix(name, "on") {
		return 4
	}
	for _, part := range []string{"src", "uri", "url"} {
		if strings.Contains(name, part) {
			return 6
		}
	}
	return 0
}

func scriptMarkers(input string) (bool, string) {
	var out strings.Builder
	found := false
	for i := 0; i < len(input); i++ {
		b := input[i]
		if b != '<' {
			out.WriteByte(b)
			continue
		}
		suffix := input[i+1:]
		match := ""
		if strings.HasPrefix(suffix, "!--") {
			match = "!--"
		} else {
			tag := strings.TrimPrefix(suffix, "/")
			prefix := runePrefix(tag, 6)
			if strings.EqualFold(prefix, "script") {
				match = suffix[:len(suffix)-len(tag)+len(prefix)]
			}
		}
		if match == "" {
			out.WriteByte(b)
			continue
		}
		out.WriteString("\\x3C")
		out.WriteString(match)
		i += len(match)
		found = true
	}
	return found, out.String()
}

func expected(row fixture) string {
	b := row.Byte
	alpha := strings.IndexByte(letters, b) >= 0
	alnum := alpha || strings.IndexByte(digits, b) >= 0
	white := strings.IndexByte(space, b) >= 0
	input, tail := row.Input, row.Input[row.Offset:]
	whiteEnd := row.Offset + len(whitespace.FindString(tail))
	name := tagPattern.FindString(tail)
	tagEnd := row.Offset + len(name)
	element := elements[strings.ToLower(name)]
	attrEnd, msg := len(input), ""
	if first := attrStop.FindStringIndex(tail); first != nil {
		attrEnd = row.Offset + first[0]
		if strings.IndexByte("'\"<", input[attrEnd]) >= 0 {
			msg = strconv.Quote(input[attrEnd:attrEnd+1]) + " in attribute name: " + strconv.Quote(runePrefix(input, 32))
			attrEnd = -1
		}
	}
	match := -1
	size := len(row.Tag)
	for pos := 0; pos+2+size < len(input); pos++ {
		if input[pos:pos+2] == "</" && strings.EqualFold(input[pos+2:pos+2+size], row.Tag) &&
			strings.IndexByte("> \t\n\f/", input[pos+2+size]) >= 0 {
			match = pos
			break
		}
	}
	found, escaped := scriptMarkers(input)
	return fmt.Sprintf("%t|%t|%t|%t|%d|%d:%d|%d:%s|%d|%t|%s|%d", alpha, alnum, white, white || alnum,
		whiteEnd, tagEnd, element, attrEnd, wire(msg), match, found, wire(escaped), plainOrClass(input))
}

func main() {
	var cases []fixture
	tags := []string{"script", "style", "textarea", "title", "meta"}
	for a := range 256 {
		for b := range 256 {
			input := string([]byte{byte(a), byte(b)})
			i := (a + b) % 3
			cases = append(cases, fixture{Byte: byte(a), Offset: i, Input: input, Tag: tags[(a+b)%len(tags)]})
		}
	}
	for _, tag := range tags {
		for b := range 256 {
			upper := strings.ToUpper(tag)
			for _, input := range []string{fmt.Sprintf("</%s%c", upper, byte(b)), fmt.Sprintf("</%s%c</%s>", upper, byte(b), tag),
				fmt.Sprintf("%s-%c", upper, byte(b)), fmt.Sprintf("%s:%c", upper, byte(b))} {
				cases = append(cases, fixture{Byte: byte(b), Input: input, Tag: tag})
			}
		}
	}
	known := strings.Fields(plainNames + " " + urlNames + " " + unsafeNames + " style srcdoc srcset on onclick onclickurl userurl x-src x:a data-x xlink:href xmlns:x :url xx:zz:src")
	for _, name := range known {
		for _, pre := range []string{"", "xlink:", "xmlns:", "data-", "data-xmlns:"} {
			for _, suffix := range []string{"", "-", "url"} {
				cases = append(cases, fixture{Input: pre + name + suffix, Tag: "script"})
			}
		}
	}
	for _, input := range []string{"<!--", "</SCRIPT", "<ſcript", "</ſCrIPT>", "<script<scripture</SCRIPT<!--", "<scr\xffipt>",
		" \t\n\f\r\v", strings.Repeat("界", 33) + "<", strings.Repeat("\xff", 33) + "\"", "data-xmlns:href", "</script\r</script>"} {
		for i := 0; i <= len(input); i++ {
			cases = append(cases, fixture{Input: input, Offset: i, Tag: "script"})
		}
	}
	boundaries := len(cases)
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for i := range 20_000 {
			tag := tags[random.Intn(len(tags))]
			data := make([]byte, random.Intn(42))
			_, err := random.Read(data)
			must(err)
			input := string(data)
			switch i % 5 {
			case 0:
				input = strings.ToUpper(tag) + input
			case 1:
				input = " \f\t" + input
			case 2:
				input += "<" + tag + "</" + strings.ToUpper(tag) + ">"
			case 3:
				input = "data-" + known[random.Intn(len(known))] + input
			}
			cases = append(cases, fixture{Byte: byte(random.Intn(256)), Offset: random.Intn(len(input) + 1), Input: input, Tag: tag})
		}
	}
	var input bytes.Buffer
	for _, r := range cases {
		fmt.Fprint(&input, r.Byte, " ", r.Offset, " ", len(r.Tag))
		row := r.Tag + r.Input
		for i := range len(row) {
			fmt.Fprint(&input, " ", row[i])
		}
		input.WriteByte('\n')
	}
	file, err := os.CreateTemp("", "golean-html-lexical")
	must(err)
	defer os.Remove(file.Name())
	defer file.Close()
	enc := gob.NewEncoder(file)
	for i, lean := range check.LeanRows("godiff-html-template-html-lexical", len(cases), &input) {
		row := cases[i]
		row.Want = expected(row)
		if lean != row.Want {
			log.Fatalf("row %d %+v: Lean %q", i, row, lean)
		}
		must(enc.Encode(row))
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_HTML_LEXICAL", file.Name()))
	must(check.TestInPackage("html/template", "TestGoLeanHTMLLexical",
		"difftest/html/template/html-lexical/testdata/html_lexical_test.go"))
	fmt.Printf("%d HTML lexical cases agree, including %d boundaries and seeds 17, 2718, 65537\n", len(cases), boundaries)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

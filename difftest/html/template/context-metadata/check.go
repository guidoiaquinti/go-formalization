package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math"
	"math/rand"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

var states = strings.Fields(`stateText stateTag stateAttrName stateAfterName stateBeforeValue stateHTMLCmt
	stateRCDATA stateAttr stateURL stateSrcset stateJS stateJSDqStr stateJSSqStr stateJSTmplLit
	stateJSRegexp stateJSBlockCmt stateJSLineCmt stateJSHTMLOpenCmt stateJSHTMLCloseCmt stateCSS
	stateCSSDqStr stateCSSSqStr stateCSSDqURL stateCSSSqURL stateCSSURL stateCSSBlockCmt stateCSSLineCmt
	stateError stateMetaContent stateMetaContentURL stateDead`)
var delims = []string{"delimNone", "delimDoubleQuote", "delimSingleQuote", "delimSpaceOrTagEnd"}
var urls = []string{"urlPartNone", "urlPartPreQuery", "urlPartQueryOrFrag", "urlPartUnknown"}
var js = []string{"jsCtxRegexp", "jsCtxDivOp", "jsCtxUnknown"}
var attrs = []string{"attrNone", "attrScript", "attrScriptType", "attrStyle", "attrURL", "attrSrcset", "attrMetaContent"}
var comments = map[string]bool{
	"stateHTMLCmt": true, "stateJSBlockCmt": true, "stateJSLineCmt": true, "stateJSHTMLOpenCmt": true,
	"stateJSHTMLCloseCmt": true, "stateCSSBlockCmt": true, "stateCSSLineCmt": true,
}
var tags = map[string]bool{
	"stateTag": true, "stateAttrName": true, "stateAfterName": true, "stateBeforeValue": true, "stateAttr": true,
}
var literals = map[string]bool{
	"stateJSDqStr": true, "stateJSSqStr": true, "stateJSTmplLit": true, "stateJSRegexp": true,
}
var elements = []string{"elementNone", "elementScript", "elementStyle", "elementTextarea", "elementTitle", "elementMeta"}

type fixture struct {
	Codes    [6]byte
	Depth    []int
	Present  bool
	Error    byte
	Mutation byte
	Name     string
	Want     string
}

func enumName(prefix string, names []string, value byte) string {
	if int(value) < len(names) {
		return names[value]
	}
	return fmt.Sprintf("%s(%d)", prefix, value)
}

func expected(c fixture) string {
	fields := []string{
		enumName("state", states, c.Codes[0]), enumName("delim", delims, c.Codes[1]),
		enumName("urlPart", urls, c.Codes[2]), enumName("jsCtx", js, c.Codes[3]),
		enumName("attr", attrs, c.Codes[4]), enumName("element", elements, c.Codes[5]),
	}
	depth := fmt.Sprint(c.Depth)
	errorText := "<nil>"
	if c.Error != 0 {
		errorText = "html/template: fixture<&"
	}
	display := fmt.Sprintf("{%s %s %s %s %s %s %s %s}",
		fields[0], fields[1], fields[2], fields[3], depth, fields[4], fields[5], errorText)
	same := c.Mutation == 0 || c.Mutation == 9 || c.Mutation == 10 || c.Mutation == 11 && c.Error == 0
	mangled := c.Name
	if c.Codes[0] != 0 {
		var parts []string
		for i := 1; i <= 3; i++ {
			if c.Codes[i] != 0 {
				parts = append(parts, fields[i])
			}
		}
		if c.Present {
			parts = append(parts, "jsBraceDepth("+depth+")")
		}
		for i := 4; i <= 5; i++ {
			if c.Codes[i] != 0 {
				parts = append(parts, fields[i])
			}
		}
		mangled += "$htmltemplate_" + strings.Join(append([]string{fields[0]}, parts...), "_")
	}
	return fmt.Sprintf("%s %s %s %s %s x%x %t x%x true %t %t %t %t %t",
		fields[0], fields[1], fields[2], fields[4], fields[5], display, same, mangled,
		c.Present, len(c.Depth) > 0, comments[fields[0]], tags[fields[0]], literals[fields[0]])
}

func main() {
	cases := []fixture{{}}
	for value := range 256 {
		for mutation := range 12 {
			code := byte(value)
			c := fixture{Codes: [6]byte{code, code, code, code, code, code}, Depth: nil, Present: value%2 == 0,
				Error: byte(value % 3), Mutation: byte(mutation), Name: "root<&\xff"}
			cases = append(cases, c)
		}
	}
	boundaries := len(cases)
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for i := range 20_000 {
			c := fixture{Present: random.Intn(2) == 0, Error: byte(random.Intn(3)), Mutation: byte(i % 12)}
			for j := range c.Codes {
				if i%3 == 0 {
					c.Codes[j] = byte(random.Intn(4))
				} else {
					c.Codes[j] = byte(random.Uint32())
				}
			}
			if c.Present {
				c.Depth = make([]int, random.Intn(6))
				for j := range c.Depth {
					c.Depth[j] = []int{math.MinInt, -1, 0, 1, int(random.Uint64()), math.MaxInt}[random.Intn(6)]
				}
			}
			name := make([]byte, random.Intn(9))
			random.Read(name)
			c.Name = string(name)
			cases = append(cases, c)
		}
	}
	var input bytes.Buffer
	for _, c := range cases {
		for _, code := range c.Codes {
			fmt.Fprint(&input, code, " ")
		}
		depthPresent := 0
		if c.Present {
			depthPresent = 1
		}
		fmt.Fprint(&input, c.Error, " ", depthPresent, " ", c.Mutation, " ", len(c.Depth))
		for _, n := range c.Depth {
			fmt.Fprint(&input, " ", n)
		}
		for i := range len(c.Name) {
			fmt.Fprint(&input, " ", c.Name[i])
		}
		input.WriteByte('\n')
	}

	file, err := os.CreateTemp("", "golean-html-context-metadata")
	must(err)
	defer os.Remove(file.Name())
	defer file.Close()
	encoder := gob.NewEncoder(file)
	for i, lean := range check.LeanRows("godiff-html-template-context-metadata", len(cases), &input) {
		c := cases[i]
		c.Want = expected(c)
		if lean != c.Want {
			log.Fatalf("case %+v: Lean got %q", c, lean)
		}
		must(encoder.Encode(c))
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_HTML_CONTEXT_METADATA", file.Name()))
	must(check.TestInPackage("html/template", "TestGoLeanContextMetadata",
		"difftest/html/template/context-metadata/testdata/context_metadata_test.go"))
	fmt.Printf("%d context cases agree, including %d boundaries and seeds 17, 2718, 65537\n", len(cases), boundaries)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

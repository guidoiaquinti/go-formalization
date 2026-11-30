package main

import (
	"bufio"
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"net/url"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Root, Nested, Line, Col, EndLine, EndCol int
	Path, Want                               string
}

func main() {
	f, err := os.CreateTemp("", "golean-compiler-logopt-paths-")
	must(err)
	defer os.Remove(f.Name())
	out := bufio.NewWriter(f)
	enc := gob.NewEncoder(out)
	compare := func(label string, rows []fixture) {
		var input bytes.Buffer
		for i := range rows {
			c := &rows[i]
			c.Want = oracle(*c)
			win := 0
			if os.PathSeparator == '\\' {
				win = 1
			}
			fmt.Fprint(&input, win, " ", c.Root, " ", c.Nested, " ", c.Line, " ", c.Col, " ", c.EndLine, " ", c.EndCol)
			for j := range len(c.Path) {
				fmt.Fprint(&input, " ", c.Path[j])
			}
			fmt.Fprintln(&input)
		}
		for i, got := range check.LeanRows("godiff-compiler-logopt-paths", len(rows), &input) {
			c := rows[i]
			if got != c.Want {
				log.Fatalf("%s row %d %+v: got %q want %q", label, i, c, got, c.Want)
			}
			must(enc.Encode(c))
		}
		fmt.Printf("%s: %d observations\n", label, len(rows))
	}
	prefixes := []string{"", "/", "//", "$GOROOT", "$GOROOT/", "/C:", "/a:", "/1:", "dir/", "C:\\", "*"}
	var fixed []fixture
	for _, p := range prefixes {
		for _, tail := range []string{"", "foo.go", "/x", "x y.go", "%20", "é.go", "界.go", "x\\y", "#x", "?q"} {
			for root := range 2 {
				for nested := range 4 {
					fixed = append(fixed, fixture{root, nested, 7, 300, 1048574, 4, p + tail, ""})
				}
			}
		}
	}
	compare("boundaries", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		r := rand.New(rand.NewSource(seed))
		alphabet := []rune("AbZx07+/\\ $GORO壹é😀#?%_:.!@")
		for block := range 4 {
			rows := make([]fixture, 5000)
			for i := range rows {
				n := r.Intn(30)
				tail := make([]rune, n)
				for j := range tail {
					tail[j] = alphabet[r.Intn(len(alphabet))]
				}
				rows[i] = fixture{r.Intn(2), r.Intn(4), r.Intn(1 << 21), r.Intn(512), r.Intn(1 << 21), r.Intn(512), prefixes[r.Intn(len(prefixes))] + string(tail), ""}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(out.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_COMPILER_LOGOPT_PATHS", f.Name()))
	must(check.TestInPackage("cmd/compile/internal/logopt", "TestGoLeanLogoptPaths", "difftest/cmd/compile/logopt-paths/testdata/paths_test.go"))
}

func oracle(c fixture) string {
	fix := func(s string) string { return strings.ReplaceAll(s, string(os.PathSeparator), "/") }
	root := func(s string) string {
		if s == "" {
			return "__unnamed__"
		}
		if rest, ok := strings.CutPrefix(s, "$GOROOT/"); ok && c.Root != 0 {
			return "/tool root/" + rest
		}
		return s
	}
	fileURI := func(s string) string { u := url.URL{Scheme: "file", Path: fix(s)}; return u.String() }
	a, b, d, e := c.Line, min(c.Col, 255), c.EndLine, min(c.EndCol, 255)
	if a >= 1048574 {
		a, b = 1048574, 0
	}
	if d >= 1048574 {
		d, e = 1048574, 0
	}
	left := fmt.Sprintf("%s:%d,%d,%d,%d", wire(fileURI(root(c.Path))), a, b, d, e)
	right := fmt.Sprintf("%s:%d,%d,%d,%d", wire(fileURI(root(""))), d, e, a, b)
	related := []string{":0,0,0,0:112"}
	for i := range c.Nested {
		location := left
		if i%2 != 0 {
			location = right
		}
		related = append(related, location+":"+wire("inlineLoc"))
	}
	s := c.Path
	drive := len(s) >= 4 && s[0] == '/' && s[2] == ':' &&
		(('a' <= s[1] && s[1] <= 'z') || ('A' <= s[1] && s[1] <= 'Z'))
	return strings.Join([]string{wire(fix(s)), wire(root(s)), wire(fileURI(s)), strconv.FormatBool(drive), left, strings.Join(related, "/")}, "|")
}
func wire(s string) string {
	out := make([]string, len(s))
	for i := range len(s) {
		out[i] = strconv.Itoa(int(s[i]))
	}
	return strings.Join(out, ",")
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand/v2"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

const punctuation = ".,:;?!"

var hostRun = regexp.MustCompile(`^[a-zA-Z0-9_@.\[\]:-]+`)
var pathRun = regexp.MustCompile(`^[a-zA-Z0-9$'()*+&#=@~_/\[\]{}%.,:;?!-]*`)

// balanced checks a whole candidate path, rather than tracking the last
// accepted endpoint as bytes are consumed.
func balanced(path string) bool {
	var open []byte
	for i := range len(path) {
		b := path[i]
		switch b {
		case '(', '[', '{':
			open = append(open, b)
		case ')', ']', '}':
			if len(open) == 0 {
				return false
			}
			match := open[len(open)-1]
			if match == '(' && b != ')' || match == '[' && b != ']' || match == '{' && b != '}' {
				return false
			}
			open = open[:len(open)-1]
		}
	}
	return len(open) == 0
}

func expected(text string) (string, bool) {
	scheme, body, found := strings.Cut(text, "://")
	if !found {
		return "", false
	}
	switch scheme {
	case "file", "ftp", "gopher", "http", "https", "mailto", "nntp":
	default:
		return "", false
	}
	host := hostRun.FindString(body)
	if host == "" || strings.ContainsRune(punctuation, rune(host[0])) {
		return "", false
	}
	host = strings.TrimRight(host, punctuation)
	path := pathRun.FindString(body[len(host):])
	for end := len(path); end > 0; end-- {
		if !strings.ContainsRune(punctuation, rune(path[end-1])) && balanced(path[:end]) {
			return text[:len(scheme)+3+len(host)+end], true
		}
	}
	return text[:len(scheme)+3+len(host)], true
}

func wire(value string) string {
	parts := make([]string, len(value))
	for i := range len(value) {
		parts[i] = strconv.Itoa(int(value[i]))
	}
	return strings.Join(parts, ",")
}

func compare() error {
	type fixture struct {
		Input, Prefix string
		OK            bool
	}
	var cases []fixture
	var lean strings.Builder
	add := func(input string) {
		prefix, ok := expected(input)
		cases = append(cases, fixture{input, prefix, ok})
		fmt.Fprint(&lean, len(input))
		for i := range len(input) {
			fmt.Fprintf(&lean, " %d", input[i])
		}
		lean.WriteByte('\n')
	}
	for _, input := range []string{
		"", "ftp://", "ftp://x", "https://example.org", "HTTP://example.org", "example.org",
		"https:://example.org", "http:/example.org", "file:///example", "https://.example.org",
		"https://example.org.,:;?!", "https://example.org.:/guide",
		"https://example.org/guide?! then", "https://example.org/a(x[y{z}]). then",
		"https://example.org/a(x[y)z]", "https://example.org/a(x[y{z}]", "https://example.org/a]b",
		"https://example.org/a(x)/more", "https://example.org/docs?chapter=one#intro",
		"https://user@[::1]:8080/docs", "http://example.org/α", "https://example.org/docs—continuation",
		"mailto://reader@example.org", "gopher://example.org/0/notes", "nntp://example.org/group",
		"file://localhost/guide", "https://example.org/path/()[]{}",
	} {
		add(input)
	}
	schemes := []string{"file", "ftp", "gopher", "http", "https", "mailto", "nntp", "hTTp", "docs", "web"}
	hosts := []string{"x", "example.org", "local-docs", "user@example.org", "localhost:8080",
		"user@[::1]:8080", ".example.org", ":bad", "", "a..."}
	endings := []string{"", " sentence", "—followed", "...", ": ", "?", "。"}
	fragments := []string{"/docs", "/notes", "/a", "section", ")", "(", "[", "]", "{", "}", "%20",
		"?(a)", "/(draft)", "-", ".", ":", ",", "?", "!", "#slot", "!;?", "é", " next"}
	seeds := []uint64{17, 2718, 65537}
	for _, seed := range seeds {
		random := rand.New(rand.NewPCG(seed, 0))
		for i := range 20000 {
			scheme := schemes[random.IntN(len(schemes))]
			host := hosts[random.IntN(len(hosts))]
			separator := "://"
			if i%11 == 0 {
				separator = []string{":/", "/", ":///", ":://"}[random.IntN(4)]
			}
			var path strings.Builder
			if i%3 != 0 {
				path.WriteByte('/')
			}
			for range random.IntN(7) {
				path.WriteString(fragments[random.IntN(len(fragments))])
			}
			add(scheme + separator + host + path.String() + endings[random.IntN(len(endings))])
		}
	}
	dir, err := os.MkdirTemp("", "golean-doc-comment-auto-url-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "cases.json")
	rows, err := json.Marshal(cases)
	if err != nil {
		return err
	}
	if err := os.WriteFile(path, rows, 0600); err != nil {
		return err
	}
	const casesEnv = "GOLEAN_DOC_COMMENT_AUTO_URL_CASES"
	if err := os.Setenv(casesEnv, path); err != nil {
		return err
	}
	defer os.Unsetenv(casesEnv)
	const fixturePath = "difftest/go/doc/comment/auto-url/testdata/auto_url_test.go"
	if err := check.TestInPackage("go/doc/comment", "TestGoLeanDocCommentAutoURL", fixturePath); err != nil {
		return err
	}
	for i, got := range check.LeanRows("godiff-doc-comment-auto-url", len(cases), strings.NewReader(lean.String())) {
		want := "miss"
		if cases[i].OK {
			want = "ok:" + wire(cases[i].Prefix)
		}
		if got != want {
			return fmt.Errorf("case %d %q: Lean returned %q, want %q", i, cases[i].Input, got, want)
		}
	}
	fmt.Printf("go/doc/comment.autoURL: %d Go and Lean cases agree (PCG seeds %v, stream 0)\n", len(cases), seeds)
	return nil
}

func main() {
	if err := compare(); err != nil {
		log.Fatal(err)
	}
}

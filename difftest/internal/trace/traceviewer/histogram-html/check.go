package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type testCase struct {
	Present, Count, Minimum, Maximum int
	Buckets                          []int
	Digest                           [32]byte
	Links                            [][2]int64
}

func boundary(i int) time.Duration {
	return time.Duration(math.Exp(float64(i) * math.Log(math.Pow(10, 1.0/5))))
}

func spec(tc testCase) (string, [][2]int64) {
	if tc.Present == 0 || tc.Count == 0 {
		return "", nil
	}
	var out strings.Builder
	var links [][2]int64
	out.WriteString("<table>")
	richest := 0
	for _, count := range tc.Buckets {
		richest = max(richest, count)
	}
	for i := tc.Minimum; i <= tc.Maximum; i++ {
		count := tc.Buckets[i]
		start := boundary(i)
		label := start.String()
		if count > 0 {
			end := boundary(i + 1)
			links = append(links, [2]int64{int64(start), int64(end)})
			label = fmt.Sprintf("<a href=\"/window?low=%d&high=%d\">%s</a>", start, end, label)
		}
		fmt.Fprintf(&out, "<tr><td class=\"histoTime\" align=\"right\">%s</td>", label)
		fmt.Fprintf(&out, "<td><div style=\"width:%dpx;background:blue;position:relative\">&nbsp;</div></td>", 400*count/richest)
		fmt.Fprintf(&out, "<td align=\"right\"><div style=\"position:relative\">%d</div></td></tr>\n", count)
	}
	fmt.Fprintf(&out, "<tr><td align=\"right\">%s</td></tr></table>", boundary(tc.Maximum+1))
	return out.String(), links
}

func run() error {
	var input bytes.Buffer
	var cases []testCase
	add := func(tc testCase) {
		fmt.Fprintf(&input, "%d %d %d %d %d", tc.Present, tc.Count, tc.Minimum, tc.Maximum, len(tc.Buckets))
		for _, count := range tc.Buckets {
			fmt.Fprintf(&input, " %d", count)
		}
		for i := 0; i <= tc.Maximum+1; i++ {
			fmt.Fprintf(&input, " %d", boundary(i))
		}
		fmt.Fprintln(&input)
		html, links := spec(tc)
		tc.Digest, tc.Links = sha256.Sum256([]byte(html)), links
		cases = append(cases, tc)
	}
	add(testCase{})
	add(testCase{Present: 1})
	add(testCase{Present: 1, Count: 5, Buckets: []int{5}, Minimum: 0, Maximum: 0})
	add(testCase{Present: 1, Count: 13, Buckets: []int{4, 0, 9}, Minimum: 0, Maximum: 2})
	add(testCase{Present: 1, Count: 13, Buckets: []int{9, 0, 4}, Minimum: 1, Maximum: 2})
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for i := range 20000 {
			minimum := random.IntN(86)
			maximum := minimum + random.IntN(5)
			buckets := make([]int, maximum+1+random.IntN(3))
			count := 0
			for j := minimum; j <= maximum; j++ {
				if random.IntN(3) != 0 {
					buckets[j] = random.IntN(1000)
					count += buckets[j]
				}
			}
			if i%4 == 0 && minimum > 0 {
				buckets[0] = 1000
				count += buckets[0]
			}
			add(testCase{Present: 1, Count: count, Minimum: minimum, Maximum: maximum, Buckets: buckets})
		}
	}
	for i, got := range check.LeanRows("godiff-traceviewer-histogram-html", len(cases), &input) {
		html, ok := strings.CutPrefix(got, "html|")
		digest := sha256.Sum256([]byte(strings.ReplaceAll(html, "\\n", "\n")))
		if !ok || digest != cases[i].Digest {
			want, _ := spec(cases[i])
			return fmt.Errorf("case %d: Lean returned %q, want %q", i, html, want)
		}
	}
	dir, err := os.MkdirTemp("", "golean-traceviewer-histogram-html-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	data, err := json.Marshal(cases)
	if err != nil {
		return err
	}
	path := filepath.Join(dir, "cases.json")
	if err := os.WriteFile(path, data, 0600); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_TRACEVIEWER_HISTOGRAM_HTML_CASES", path); err != nil {
		return err
	}
	const fixture = "difftest/internal/trace/traceviewer/histogram-html/testdata/histogram_html_test.go"
	if err := check.TestInPackage("internal/trace/traceviewer", "TestGoLeanHistogramHTML", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched histogram HTML on %d profiles\n", len(cases))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

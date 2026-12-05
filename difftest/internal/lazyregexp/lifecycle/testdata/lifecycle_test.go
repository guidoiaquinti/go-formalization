package lazyregexp

import (
	"bytes"
	"fmt"
	"math/rand"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanLazyRegexpLifecycle(t *testing.T) {
	original := inTest
	defer func() { inTest = original }()
	var rows bytes.Buffer
	wire := func(s string) string {
		fields := make([]string, len(s))
		for i := range len(s) {
			fields[i] = strconv.Itoa(int(s[i]))
		}
		return ":" + strings.Join(fields, ",")
	}
	state := func(r *Regexp) string {
		compiled := "-"
		if r.rx != nil {
			compiled = wire(r.rx.String())
		}
		return wire(r.str) + "/" + compiled
	}
	panics := func(call func()) (failed bool) {
		defer func() { failed = recover() != nil }()
		call()
		return
	}
	bit := func(b bool) int {
		if b {
			return 1
		}
		return 0
	}
	observe := func(source string, eager bool, calls []int) {
		t.Helper()
		inTest = eager
		_, parseErr := regexp.Compile(source)
		fmt.Fprintf(&rows, "%d %d %d", bit(eager), bit(parseErr == nil), len(source))
		for i := range len(source) {
			fmt.Fprintf(&rows, " %d", source[i])
		}
		for _, call := range calls {
			fmt.Fprintf(&rows, " %d", call)
		}
		var r *Regexp
		failed := panics(func() { r = New(source) })
		if failed != (eager && parseErr != nil) {
			t.Fatalf("New(%q), eager=%t: panic=%t", source, eager, failed)
		}
		if failed {
			rows.WriteString("|panic\n")
			return
		}
		fmt.Fprintf(&rows, "|%s", state(r))
		for _, call := range calls {
			var returned, before *regexp.Regexp
			before = r.rx
			failed := panics(func() {
				if call == 0 {
					returned = r.re()
				} else {
					r.build()
				}
			})
			if call == 0 && !failed && (returned != r.rx || before != nil && returned == nil) {
				t.Fatalf("re() returned an unexpected regexp for %q", source)
			}
			fmt.Fprintf(&rows, " %t/%s", failed, state(r))
		}
		rows.WriteByte('\n')
	}
	fixed := []string{"", "a+", "(?P<name>ab)?", "[", "\\", "[z-a]", "\xff", "(?:é|a){2}"}
	for _, source := range fixed {
		observe(source, false, []int{0, 0, 1, 0})
		observe(source, true, []int{0, 1, 1, 0})
	}
	atoms := []string{"", "a", "é", ".*", "^", "[a-c]", "[", ")", "|", "\\", "?", "\xff", "(a)"}
	for _, seed := range []int64{17, 103, 2027} {
		random := rand.New(rand.NewSource(seed))
		for range 17000 {
			var source strings.Builder
			for range random.Intn(7) {
				source.WriteString(atoms[random.Intn(len(atoms))])
			}
			calls := make([]int, 1+random.Intn(7))
			for i := range calls {
				calls[i] = random.Intn(2)
			}
			observe(source.String(), random.Intn(2) == 0, calls)
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_LAZYREGEXP_LIFECYCLE_ROWS"), rows.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
}

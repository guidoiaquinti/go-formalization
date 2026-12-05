package fmt_test

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
)

func specRuneTransitions(count, limit, flags int, r rune, width, tag int) []string {
	initialEOF := flags&1 != 0
	nextCount, reads := count, 0
	eof := initialEOF
	if initialEOF || count >= limit {
		r, width, tag = 0, 0, 1
	} else {
		reads = 1
		if tag == 0 {
			nextCount++
			eof = flags&2 != 0 && r == '\n'
		} else {
			eof = tag == 1
		}
	}
	next := fmt.Sprintf("%d,%t,%d,0", nextCount, eof, reads)
	read := fmt.Sprintf("%d,%d,%d,%s", r, width, tag, next)
	unread := fmt.Sprintf("%d,false,0,1", count-1)
	switch tag {
	case 1:
		return []string{read, unread, "-1,0," + next, "0,2," + next, "3," + next}
	case 2:
		return []string{read, unread, "0,1," + next, "0,1," + next, "1," + next}
	default:
		success := fmt.Sprintf("%d,0,%s", r, next)
		return []string{read, unread, success, success, fmt.Sprintf("0,%d,false,1,1", count)}
	}
}

func specLookahead(count, limit, flags int, r rune, tag int, allowed string) []string {
	var reads int
	eof := flags&1 != 0
	if eof || count >= limit {
		tag = 1
	} else {
		reads = 1
		eof = tag == 1
	}
	if tag != 0 {
		panicTag := 0
		if tag == 2 {
			panicTag = 1
		}
		snapshot := fmt.Sprintf("false,%d,%d,%t,%d,0,3a", panicTag, count, eof, reads)
		return []string{snapshot, snapshot, snapshot, snapshot}
	}
	matched := strings.IndexRune(allowed, r) >= 0
	readEOF := flags&2 != 0 && r == '\n'
	consumed := fmt.Sprintf("%t,0,%d,%t,1,0,3a", matched, count+1, readEOF)
	restored := fmt.Sprintf("%t,0,%d,false,1,1,3a", matched, count)
	accepted := restored
	if matched {
		accepted = consumed + fmt.Sprintf("%x", string(r))
	}
	return []string{consumed, accepted, restored, accepted}
}

func TestGoLeanFmtScannerRune(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_FMT_SCANNER_RUNE_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	for i := 1; scanner.Scan(); i++ {
		input, output, found := strings.Cut(scanner.Text(), "|")
		if !found {
			t.Fatalf("case %d: missing Lean output", i)
		}
		var count, limit, flags, width, tag int
		var r rune
		if _, err := fmt.Sscan(input, &count, &limit, &flags, &r, &width, &tag); err != nil {
			t.Fatal(err)
		}
		fields := strings.Fields(input)[6:]
		allowedBytes := make([]byte, len(fields))
		for j, field := range fields {
			value, err := strconv.ParseUint(field, 10, 8)
			if err != nil {
				t.Fatal(err)
			}
			allowedBytes[j] = byte(value)
		}
		allowed := string(allowedBytes)
		snapshots := specRuneTransitions(count, limit, flags, r, width, tag)
		want := strings.Join(append(snapshots, specLookahead(count, limit, flags, r, tag, allowed)...), "|")
		got := strings.Join(fmt.GoLeanFmtScannerRune(count, limit, flags, r, width, tag, allowed), "|")
		if got != want || output != want {
			t.Fatalf("case %d (%s): Go %s, Lean %s, expected %s", i, input, got, output, want)
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
}

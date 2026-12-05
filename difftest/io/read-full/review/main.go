package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"log"
	"slices"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

var marker = errors.New("review marker")

type reply struct {
	bytes string
	err   error
}

type script struct {
	replies  []reply
	requests []int
}

func (s *script) Read(p []byte) (int, error) {
	s.requests = append(s.requests, len(p))
	if len(s.replies) == 0 {
		return 0, io.EOF
	}
	next := s.replies[0]
	s.replies = s.replies[1:]
	return copy(p, next.bytes), next.err
}

func tag(err error) int {
	switch err {
	case nil:
		return 0
	case io.EOF:
		return 1
	case marker:
		return 2
	case io.ErrUnexpectedEOF:
		return 3
	case io.ErrShortBuffer:
		return 4
	default:
		log.Fatalf("unexpected error identity: %v", err)
		return -1
	}
}

func main() {
	cases := []struct {
		name            string
		least           bool
		size, threshold int
		steps           []reply
		want            string
		failure         error
		requests        []int
	}{
		{"three successful reads", false, 3, 3, []reply{{"a", nil}, {"b", nil}, {"c", nil}}, "abc", nil, []int{3, 2, 1}},
		{"completion beyond threshold", true, 5, 3, []reply{{"a", nil}, {"b", nil}, {"cde", marker}}, "abcde", nil, []int{5, 4, 3}},
		{"full preserves marker", false, 3, 3, []reply{{"a", marker}}, "a", marker, []int{3}},
		{"least preserves marker", true, 5, 3, []reply{{"a", marker}}, "a", marker, []int{5}},
		{"partial EOF after progress", false, 4, 4, []reply{{"ab", nil}, {"", io.EOF}}, "ab", io.ErrUnexpectedEOF, []int{4, 2}},
		{"empty EOF", true, 4, 2, []reply{{"", io.EOF}}, "", io.EOF, []int{4}},
		{"zero progress before completion", false, 2, 2, []reply{{"", nil}, {"xy", io.EOF}, {"unread", marker}}, "xy", nil, []int{2, 2}},
		{"script exhaustion", false, 4, 4, []reply{{"ab", nil}, {"c", nil}}, "abc", io.ErrUnexpectedEOF, []int{4, 2, 1}},
		{"short buffer", true, 4, 5, []reply{{"unread", marker}}, "", io.ErrShortBuffer, nil},
		{"empty destination", false, 0, 0, []reply{{"unread", marker}}, "", nil, nil},
		{"negative threshold", true, 4, -1, []reply{{"unread", marker}}, "", nil, nil},
	}
	var input strings.Builder
	var rows []string
	for _, c := range cases {
		probe := &script{replies: c.steps}
		buffer := bytes.Repeat([]byte{0xa5}, c.size+2)
		wantBuffer := bytes.Clone(buffer)
		copy(wantBuffer[1:], c.want)
		var n int
		var err error
		mode := 0
		if c.least {
			mode = 1
			n, err = io.ReadAtLeast(probe, buffer[1:1+c.size], c.threshold)
		} else {
			n, err = io.ReadFull(probe, buffer[1:1+c.size])
		}
		if n != len(c.want) || err != c.failure || !bytes.Equal(buffer, wantBuffer) || !slices.Equal(probe.requests, c.requests) {
			log.Fatalf("%s: Go returned (%d, %v), buffer %x, requests %v", c.name, n, err, buffer, probe.requests)
		}
		fmt.Fprintf(&input, "%d %d %d", mode, c.size, c.threshold)
		for _, step := range c.steps {
			fmt.Fprintf(&input, " %d %d", len(step.bytes), tag(step.err))
		}
		fmt.Fprintln(&input)
		rows = append(rows, fmt.Sprintf("%d %d", len(c.want), tag(c.failure)))
	}
	for i, got := range check.LeanRows("godiff-io-read-full", len(rows), strings.NewReader(input.String())) {
		if got != rows[i] {
			log.Fatalf("%s: Lean returned %q, want %q", cases[i].name, got, rows[i])
		}
	}
	fmt.Printf("%d independent ReadFull and ReadAtLeast controls matched Go and Lean\n", len(rows))
}

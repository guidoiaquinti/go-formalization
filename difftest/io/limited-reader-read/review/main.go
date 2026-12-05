package main

import (
	"errors"
	"fmt"
	"io"
	"log"
	"slices"
)

type callback func([]byte) (int, error)

func (f callback) Read(p []byte) (int, error) { return f(p) }

func main() {
	marker := errors.New("review marker")
	for _, c := range []struct {
		limit                     int64
		buffer, request, reported int
		remaining                 int64
		wantError                 error
	}{
		{-1, 3, -1, 0, -1, io.EOF},
		{0, 3, -1, 0, 0, io.EOF},
		{5, 0, 0, 0, 5, marker},
		{2, 4, 2, 1, 1, marker},
		{4, 2, 2, 1, 3, marker},
	} {
		r := &io.LimitedReader{N: c.limit}
		var requests []int
		r.R = callback(func(p []byte) (int, error) {
			requests = append(requests, len(p))
			if r.N != c.limit {
				log.Fatalf("callback observed limit %d, want initial %d", r.N, c.limit)
			}
			return copy(p, []byte{7}[:c.reported]), marker
		})
		buf := make([]byte, c.buffer+2)
		n, err := r.Read(buf[1 : 1+c.buffer])
		var wantRequests []int
		if c.request >= 0 {
			wantRequests = []int{c.request}
		}
		wantBuffer := make([]byte, len(buf))
		if c.reported != 0 {
			wantBuffer[1] = 7
		}
		if !slices.Equal(requests, wantRequests) || !slices.Equal(buf, wantBuffer) ||
			n != c.reported || err != c.wantError || r.N != c.remaining {
			log.Fatalf("limit %d: requests %v, bytes %v, count %d, error %v, remaining %d",
				c.limit, requests, buf, n, err, r.N)
		}
	}
	fmt.Println("5 cases passed; skipping the zero-length request or subtracting the requested count disagrees")
}

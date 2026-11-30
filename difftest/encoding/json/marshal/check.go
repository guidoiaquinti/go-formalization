package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	jsonv2 "encoding/json/v2"
	"errors"
	"fmt"
	"log"
	"math/rand"
	"strconv"
	"strings"
	"time"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

var sentinel = errors.New("fixture marshaler failed")

type bad struct{}

func (bad) MarshalJSON() ([]byte, error) { return nil, sentinel }

func main() {
	var wire bytes.Buffer
	var expected []string
	add := func(value any, want string, invalid bool) {
		got, err := json.Marshal(value)
		delegated, delegateErr := jsonv2.Marshal(value, json.DefaultOptionsV1())
		if invalid {
			if got != nil || err == nil || delegateErr == nil || err.Error() != delegateErr.Error() ||
				(errors.Is(delegateErr, sentinel) && !errors.Is(err, sentinel)) {
				log.Fatalf("%T: Marshal %q, %v; delegated %q, %v", value, got, err, delegated, delegateErr)
			}
			fmt.Fprintln(&wire, 0)
			expected = append(expected, "error")
			return
		}
		if err != nil || delegateErr != nil || string(got) != want || string(delegated) != want {
			log.Fatalf("%T: Marshal %q, %v; delegated %q, %v; want %q",
				value, got, err, delegated, delegateErr, want)
		}
		fields := make([]string, len(delegated))
		fmt.Fprint(&wire, 1)
		for i, b := range delegated {
			fmt.Fprint(&wire, " ", b)
			fields[i] = strconv.Itoa(int(b))
		}
		fmt.Fprintln(&wire)
		expected = append(expected, "ok "+strings.Join(fields, ","))
	}
	add([]int(nil), "null", false)
	add([]int{}, "[]", false)
	add(map[string]int(nil), "null", false)
	add("<&>", `"\u003c\u0026\u003e"`, false)
	add([2]byte{1, 2}, "[1,2]", false)
	add(time.Duration(7), "7", false)
	add(bad{}, "", true)
	add(make(chan int), "", true)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for range 20_000 {
			x, y := byte(rng.Uint32()), byte(rng.Uint32())
			n := int64(rng.Uint64())
			switch rng.Intn(5) {
			case 0:
				add(n, strconv.FormatInt(n, 10), false)
			case 1:
				add([2]byte{x, y}, fmt.Sprintf("[%d,%d]", x, y), false)
			case 2:
				b := []byte{x, y}
				add(b, strconv.Quote(base64.StdEncoding.EncodeToString(b)), false)
			case 3:
				add(time.Duration(n), strconv.FormatInt(n, 10), false)
			case 4:
				add([]any{n, bad{}}, "", true)
			}
		}
	}
	for i, got := range check.LeanRows("godiff-json-marshal", len(expected), &wire) {
		if got != expected[i] {
			log.Fatalf("fixture %d: Lean %q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("%d Marshal cases passed\n", len(expected))
}

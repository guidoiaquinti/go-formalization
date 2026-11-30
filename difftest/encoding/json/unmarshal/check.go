package main

import (
	"bytes"
	"encoding/json"
	jsonv2 "encoding/json/v2"
	"errors"
	"fmt"
	"log"
	"math/rand"
	"strconv"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type destination struct {
	N     int64
	Label string
}

func classify(err error) string {
	var typeError *json.UnmarshalTypeError
	switch {
	case err == nil:
		return "ok"
	case errors.As(err, &typeError):
		return "type"
	default:
		log.Fatal(err)
		return ""
	}
}

func main() {
	var wire bytes.Buffer
	var want []string
	add := func(source string, expected destination, failure bool) {
		input := []byte(source)
		got, other := destination{7, "initial"}, destination{7, "initial"}
		err := json.Unmarshal(input, &got)
		delegated := jsonv2.Unmarshal(input, &other, json.DefaultOptionsV1())
		status, flag := "ok", 0
		if failure {
			status, flag = "type", 1
		}
		if got != expected || other != expected || classify(err) != status || classify(delegated) != status {
			log.Fatalf("source %q: Unmarshal %+v, %v; delegated %+v, %v; want %+v, %s",
				source, got, err, other, delegated, expected, status)
		}
		fmt.Fprint(&wire, flag, " ", other.N)
		for _, b := range input {
			fmt.Fprint(&wire, " ", b)
		}
		fmt.Fprintln(&wire)
		want = append(want, fmt.Sprintf("%s %d", status, expected.N))
	}
	add(`{"n":1,"N":2}`, destination{2, "initial"}, false)
	add(`{"N":"bad","Label":"continued"}`, destination{7, "continued"}, true)
	add("{\"Label\":\"\xff\"}", destination{7, "�"}, false)
	add(`{"Label":"\ud800"}`, destination{7, "�"}, false)
	add("null", destination{7, "initial"}, false)
	add(`{"other":2}`, destination{7, "initial"}, false)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for range 20_000 {
			n := int64(rng.Uint64())
			number := strconv.FormatInt(n, 10)
			switch rng.Intn(4) {
			case 0:
				add(`{"n":`+number+"}", destination{n, "initial"}, false)
			case 1:
				add(`{"N":0,"\u004e":`+number+"}", destination{n, "initial"}, false)
			case 2:
				add(`{"N":`+number+`,"Label":false}`, destination{n, "initial"}, true)
			case 3:
				add(`{"ignored":`+number+"}", destination{7, "initial"}, false)
			}
		}
	}
	for i, got := range check.LeanRows("godiff-json-unmarshal", len(want), &wire) {
		if got != want[i] {
			log.Fatalf("fixture %d: Lean %q, want %q", i, got, want[i])
		}
	}
	fmt.Printf("%d Unmarshal cases passed\n", len(want))
}

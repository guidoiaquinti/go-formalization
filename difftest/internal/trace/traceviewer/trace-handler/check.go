package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"math/rand/v2"
	"net/url"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type testCase struct {
	Query, Post, Want string
	Status            int
}

func run() error {
	var input bytes.Buffer
	cases := []testCase{
		{Query: "z=%GG&a=ok", Status: 500, Want: "invalid URL escape \"%GG\"\n"},
		{Query: "z=q", Post: "z=p", Status: 200, Want: "z=p&z=q"},
	}
	fmt.Fprintln(&input, "-1\n-2")
	add := func(values [3][]byte) {
		form := make(url.Values)
		var query bytes.Buffer
		for i, key := range []string{"z", "a", "b"} {
			raw := values[i]
			if raw == nil {
				fmt.Fprint(&input, "-1 ")
				continue
			}
			if query.Len() > 0 {
				query.WriteByte('&')
			}
			query.WriteString(key + "=")
			fmt.Fprintf(&input, "%d ", len(raw))
			for _, b := range raw {
				fmt.Fprintf(&query, "%%%02x", b)
				fmt.Fprintf(&input, "%d ", b)
			}
			form.Set(key, string(raw))
		}
		fmt.Fprintln(&input)
		cases = append(cases, testCase{Query: query.String(), Status: 200, Want: form.Encode()})
	}
	add([3][]byte{})
	add([3][]byte{[]byte(" ' &+</script>"), {}, {0, 0xff}})
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			var values [3][]byte
			for i := range values {
				size := random.IntN(11) - 1
				if size < 0 {
					continue
				}
				values[i] = make([]byte, size)
				for j := range values[i] {
					values[i][j] = byte(random.Uint32())
				}
			}
			add(values)
		}
	}
	for i, got := range check.LeanRows("godiff-traceviewer-trace-handler", len(cases), &input) {
		tc := cases[i]
		var want string
		if tc.Status == 200 {
			want = "200|/jsontrace?" + tc.Want
		} else {
			want = "500|" + tc.Want[:len(tc.Want)-1]
		}
		if got != want {
			return fmt.Errorf("case %d: got %q, want %q", i, got, want)
		}
	}
	file, err := os.CreateTemp("", "golean-traceviewer-trace-handler-*.json")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	encodeErr := json.NewEncoder(file).Encode(cases)
	closeErr := file.Close()
	if encodeErr != nil {
		return encodeErr
	}
	if closeErr != nil {
		return closeErr
	}
	if err := os.Setenv("GOLEAN_TRACE_HANDLER_CASES", file.Name()); err != nil {
		return err
	}
	const fixture = "difftest/internal/trace/traceviewer/trace-handler/testdata/trace_handler_test.go"
	if err := check.TestInPackage("internal/trace/traceviewer", "TestGoLeanTraceHandler", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched trace rendering and parse-error results on %d requests\n", len(cases))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const dir = "difftest/io/pipe/testdata/"
	for _, test := range []string{"TestGoLeanPipeSetup", "TestGoLeanPipeReaderClose", "TestGoLeanPipeWriterClose", "TestGoLeanPipeReaderCloseWithError", "TestGoLeanOnceErrorStore", "TestGoLeanLoadAndCloseErrors", "TestGoLeanPrivatePipeClose"} {
		if err := check.TestInPackage("io", test, dir+"export_test.go", dir+"probe_test.go"); err != nil {
			log.Fatal(err)
		}
	}
	var input strings.Builder
	input.WriteString("0 1 0\n0 2 0\n1 0 0\n1 2 0\n1 0 3\n1 2 3\n")
	expected := []string{"1 1 0 0 0 false 0 0", "2 2 0 0 0 false 0 0", "true true 1", "true true 2", "true true 1", "true true 1"}
	for _, mode := range []int{2, 3, 4} {
		for _, reader := range []int{0, 2} {
			for _, writer := range []int{0, 3} {
				want := 5
				switch {
				case reader != 0:
					want = 1
				case writer != 0:
					want = writer
				case mode == 3:
					want = 4
				}
				fmt.Fprintf(&input, "%d %d %d\n", mode, reader, writer)
				expected = append(expected, fmt.Sprintf("true true %d", want))
			}
		}
	}

	for _, mode := range []int{5, 6} {
		for _, reader := range []int{0, 2} {
			for _, writer := range []int{0, 3} {
				want := 1
				switch {
				case writer != 0:
				case reader != 0:
					want = reader
				case mode == 5:
					want = 4
				}
				fmt.Fprintf(&input, "%d %d %d\n", mode, reader, writer)
				expected = append(expected, fmt.Sprintf("true true %d", want))
			}
		}
	}
	for first := range 4 {
		for next := range 4 {
			final := first
			if final == 0 {
				final = next
			}
			fmt.Fprintf(&input, "7 %d %d\n", first, next)
			expected = append(expected, fmt.Sprintf("%d %d", first, final))
		}
	}

	for _, reader := range []int{0, 2, 3, 4} {
		fmt.Fprintf(&input, "8 %d 0\n", reader)
		expected = append(expected, fmt.Sprint(reader))
		for _, writer := range []int{0, 2, 3, 4} {
			wantRead, wantWrite := 1, 1
			if reader == 0 && writer != 0 {
				wantRead = writer
			}
			if writer == 0 && reader != 0 {
				wantWrite = reader
			}
			fmt.Fprintf(&input, "9 %d %d\n", reader, writer)
			expected = append(expected, fmt.Sprintf("%d %d", wantRead, wantWrite))
		}
	}

	for _, mode := range []int{10, 11} {
		for _, reader := range []int{0, 2, 3, 4} {
			for _, writer := range []int{0, 2, 3, 4} {
				for _, supplied := range []int{0, 2, 3, 4} {
					wantRead, wantWrite := reader, writer
					if mode == 10 && reader == 0 {
						wantRead = supplied
						if supplied == 0 {
							wantRead = 1
						}
					}
					if mode == 11 && writer == 0 {
						wantWrite = supplied
						if supplied == 0 {
							wantWrite = 5
						}
					}
					fmt.Fprintf(&input, "%d %d %d %d\n", mode, reader, writer, supplied)
					expected = append(expected, fmt.Sprintf("true true %d %d true true %d %d", wantRead, wantWrite, wantRead, wantWrite))
				}
			}
		}
	}

	for i, got := range check.LeanRows("godiff-io-pipe", len(expected), strings.NewReader(input.String())) {
		if got != expected[i] {
			log.Fatalf("profile %d: Lean=%q, want %q", i, got, expected[i])
		}
	}
	fmt.Println("2 Pipe constructions, 24 close profiles and 36 error storage and selection, and 128 private close profiles matched in Go and Lean")
}

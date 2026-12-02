package main

import (
	"bytes"
	"fmt"
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	if err := check.TestInPackage("crypto/cipher", "TestGoLeanNewCBC", "difftest/crypto/cipher/new-cbc/testdata/new_cbc_test.go"); err != nil {
		log.Fatal(err)
	}
	sizes := []int{-2, -1, 0, 1, 16}
	var wire bytes.Buffer
	var expected []string
	for kind, iv := range []string{"-", "", "21,22"} {
		for _, first := range sizes {
			for _, second := range sizes {
				fmt.Fprintln(&wire, kind, first, second)
				switch {
				case first == -2:
					expected = append(expected, "panic1|1")
				case second == -2:
					expected = append(expected, "panic2|2")
				case second < 0:
					expected = append(expected, "allocation|2")
				default:
					expected = append(expected, fmt.Sprintf("ok:%d:%s:%d|2", first, iv, second))
				}
			}
		}
	}
	if err := check.TestInPackage("crypto/cipher", "TestGoLeanNewCBCGenericModes", "difftest/crypto/cipher/new-cbc/testdata/new_cbc_test.go"); err != nil {
		log.Fatal(err)
	}
	for mode := range 2 {
		for kind, iv := range []string{"-", "", "31,22"} {
			length := 0
			if kind == 2 {
				length = 2
			}
			for _, validate := range []int{-2, -1, 0, 2} {
				for _, cached := range sizes {
					for _, scratch := range sizes {
						fmt.Fprintln(&wire, mode, kind, validate, cached, scratch)
						switch {
						case validate == -2:
							expected = append(expected, "panic1|1")
						case validate != length:
							expected = append(expected, "invalidIV|1")
						case cached == -2:
							expected = append(expected, "panic2|2")
						case scratch == -2:
							expected = append(expected, "panic3|3")
						case scratch < 0:
							expected = append(expected, "allocation|3")
						default:
							expected = append(expected, fmt.Sprintf("ok:%d:%s:%d|3", cached, iv, scratch))
						}
					}
				}
			}
		}
	}
	for i, got := range check.LeanRows("godiff-cipher-new-cbc", len(expected), &wire) {
		if got != expected[i] {
			log.Fatalf("profile %d: Lean %q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("%d Go and Lean CBC constructor profiles matched\n", len(expected))
}

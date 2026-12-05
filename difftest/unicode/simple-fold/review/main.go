package main

import (
	"fmt"
	"log"
	"unicode"
)

func main() {
	cycles := [][]rune{
		{'S', 's', 'ſ'},
		{'K', 'k', 'K'},
		{'Ǆ', 'ǅ', 'ǆ'},
		{'𐐀', '𐐨'},
		{'İ'}, {'ı'}, {0xd800}, {-1}, {unicode.MaxRune + 1},
	}
	checked := 0
	for _, cycle := range cycles {
		for i, r := range cycle {
			want := cycle[(i+1)%len(cycle)]
			if got := unicode.SimpleFold(r); got != want {
				log.Fatalf("SimpleFold(%U) = %U, want %U", r, got, want)
			}
			checked++
		}
	}
	fmt.Printf("SimpleFold passed %d independent successor observations\n", checked)
}

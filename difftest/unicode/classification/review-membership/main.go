package main

import (
	"fmt"
	"log"
	"math"
	"strings"
	"unicode"
)

func main() {
	const title = "\u01c5\u01c8\u01cb\u01f2" +
		"\u1f88\u1f89\u1f8a\u1f8b\u1f8c\u1f8d\u1f8e\u1f8f" +
		"\u1f98\u1f99\u1f9a\u1f9b\u1f9c\u1f9d\u1f9e\u1f9f" +
		"\u1fa8\u1fa9\u1faa\u1fab\u1fac\u1fad\u1fae\u1faf" +
		"\u1fbc\u1fcc\u1ffc"
	const spaces = "\t\n\v\f\r \u0085\u00a0\u1680" +
		"\u2000\u2001\u2002\u2003\u2004\u2005\u2006\u2007\u2008\u2009\u200a" +
		"\u2028\u2029\u202f\u205f\u3000"

	classify := func(r rune) {
		for _, test := range []struct {
			name      string
			got, want bool
		}{
			{"IsTitle", unicode.IsTitle(r), strings.ContainsRune(title, r)},
			{"IsSpace", unicode.IsSpace(r), strings.ContainsRune(spaces, r)},
			{"IsControl", unicode.IsControl(r), 0 <= r && r < 32 || 127 <= r && r < 160},
		} {
			if test.got != test.want {
				log.Fatalf("%s(%#x) = %t, want %t", test.name, r, test.got, test.want)
			}
		}
	}
	for r := rune(0); r <= unicode.MaxRune; r++ {
		classify(r)
	}
	outside := []rune{math.MinInt32, -256, -1, unicode.MaxRune + 1, math.MaxInt32}
	for _, r := range outside {
		classify(r)
	}
	fmt.Printf("IsTitle, IsSpace and IsControl matched explicit membership for %d signed runes each\n",
		int(unicode.MaxRune)+1+len(outside))
}

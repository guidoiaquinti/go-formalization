// Package quotecheck implements byte and rune oracles for strconv quoting checks.
package quotecheck

import (
	"fmt"
	"math"
	"strings"
	"unicode"
	"unicode/utf8"
)

var named = map[rune]string{
	'\a': "\\a", '\b': "\\b", '\f': "\\f", '\n': "\\n", '\r': "\\r", '\t': "\\t", '\v': "\\v",
}

func EscapeRune(r rune, delimiter byte, ascii, graphic bool) string {
	if r == rune(delimiter) || r == '\\' {
		return string([]byte{'\\', byte(r)})
	}
	if replacement, ok := named[r]; ok {
		return replacement
	}
	graphicRune := r
	if r < 0 {
		graphicRune = rune(uint16(r))
	}
	extraSpace := graphicRune != ' ' && unicode.Is(unicode.Zs, graphicRune)
	printable := unicode.IsPrint(r)
	if ascii && r < utf8.RuneSelf && printable || !ascii && (printable || graphic && extraSpace) {
		return string(r)
	}
	switch {
	case r < 32 || r == 127:
		return fmt.Sprintf("\\x%02x", byte(r))
	case !utf8.ValidRune(r):
		return "\\ufffd"
	case r <= math.MaxUint16:
		return fmt.Sprintf("\\u%04x", r)
	default:
		return fmt.Sprintf("\\U%08x", r)
	}
}

func QuoteRune(r rune, quote byte, ascii, graphic bool) string {
	if !utf8.ValidRune(r) {
		r = utf8.RuneError
	}
	delimiter := string([]byte{quote})
	return delimiter + EscapeRune(r, quote, ascii, graphic) + delimiter
}

func QuoteString(input string, quote byte, ascii, graphic bool) string {
	var result strings.Builder
	result.WriteByte(quote)
	for at, r := range input {
		if r == utf8.RuneError {
			_, width := utf8.DecodeRuneInString(input[at:])
			if width == 1 {
				fmt.Fprintf(&result, "\\x%02x", input[at])
				continue
			}
		}
		result.WriteString(EscapeRune(r, quote, ascii, graphic))
	}
	result.WriteByte(quote)
	return result.String()
}

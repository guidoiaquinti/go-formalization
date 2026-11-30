package strconv

func GoLeanQuoteRunePrivates(dst []byte, r rune, quote byte, ascii, graphic bool) [3]string {
	return [3]string{
		quoteRuneWith(r, quote, ascii, graphic),
		string(appendQuotedRuneWith(dst, r, quote, ascii, graphic)),
		string(appendEscapedRune(dst, r, quote, ascii, graphic)),
	}
}

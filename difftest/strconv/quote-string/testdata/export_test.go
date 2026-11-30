package strconv

func GoLeanQuoteStringPrivates(dst []byte, input string, quote byte, ascii, graphic bool) [2]string {
	return [2]string{
		quoteWith(input, quote, ascii, graphic),
		string(appendQuotedWith(dst, input, quote, ascii, graphic)),
	}
}

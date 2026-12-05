package reflect

func GoLeanAppendVarint(prefix []byte, word uintptr) []byte {
	return appendVarint(prefix, word)
}

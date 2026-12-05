package path

func GoLeanScanChunk(pattern string) (bool, string, string)     { return scanChunk(pattern) }
func GoLeanGetEsc(chunk string) (rune, string, error)           { return getEsc(chunk) }
func GoLeanMatchChunk(chunk, name string) (string, bool, error) { return matchChunk(chunk, name) }

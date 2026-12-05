package reflect

func GoLeanCvtStringRunes(src Value, target Type) (Value, bool) {
	result := cvtStringRunes(src, target)
	return result, result.flag&flagRO == src.flag.ro()
}

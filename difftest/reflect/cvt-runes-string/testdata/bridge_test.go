package reflect

func GoLeanCvtRunesString(src Value, target Type) (Value, bool) {
	result := cvtRunesString(src, target)
	return result, result.flag&flagRO == src.flag.ro()
}

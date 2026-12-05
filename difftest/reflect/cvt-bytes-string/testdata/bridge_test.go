package reflect

func GoLeanCvtBytesString(src Value, target Type) (Value, bool) {
	result := cvtBytesString(src, target)
	return result, result.flag&flagRO == src.flag.ro()
}

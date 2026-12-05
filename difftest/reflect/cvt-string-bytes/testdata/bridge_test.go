package reflect

func GoLeanCvtStringBytes(src Value, target Type) (Value, bool) {
	result := cvtStringBytes(src, target)
	return result, result.flag&flagRO == src.flag.ro()
}

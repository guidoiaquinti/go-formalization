package reflect

func GoLeanCvtUintString(src Value, target Type) (Value, bool) {
	result := cvtUintString(src, target)
	return result, result.flag&flagRO == src.flag.ro()
}

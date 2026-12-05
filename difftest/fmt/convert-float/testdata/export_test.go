package fmt

import (
	"math"
	"strconv"
)

func GoLeanFmtConvertFloat(text string, size int) (result string) {
	defer func() {
		if p := recover(); p != nil {
			failure, ok := p.(scanError)
			if !ok {
				panic(p)
			}
			num, ok := failure.err.(*strconv.NumError)
			if !ok {
				panic(p)
			}
			var status int
			switch num.Err {
			case strconv.ErrSyntax:
				status = 1
			case strconv.ErrRange:
				status = 2
			default:
				panic(p)
			}
			result = Sprintf("%s,%d,%x", num.Func, status, num.Num)
		}
	}()
	var s ss
	return strconv.FormatUint(math.Float64bits(s.convertFloat(text, size)), 10)
}

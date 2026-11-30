package strconv

import internalstrconv "internal/strconv"

func GoLeanNumberErrors(fn, num string, base, bits int, external error) ([4]*NumError, [7]error) {
	return [4]*NumError{syntaxError(fn, num), rangeError(fn, num), baseError(fn, num, base), bitSizeError(fn, num, bits)},
		[7]error{
			toError(fn, num, base, bits, internalstrconv.ErrSyntax),
			toError(fn, num, base, bits, internalstrconv.ErrRange),
			toError(fn, num, base, bits, internalstrconv.ErrBase),
			toError(fn, num, base, bits, internalstrconv.ErrBitSize),
			toError(fn, num, base, bits, nil),
			toError(fn, num, base, bits, external),
			toError(fn, num, base, bits, ErrSyntax),
		}
}

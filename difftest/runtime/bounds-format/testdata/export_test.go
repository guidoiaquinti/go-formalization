package runtime

import "internal/abi"

var GoLeanAppendIntStr = appendIntStr

func GoLeanBoundsFormat(code uint8, x int64, y int, signed bool) string {
	e := boundsError{x: x, y: y, signed: signed, code: abi.BoundsErrorCode(code)}
	e.RuntimeError()
	return e.Error()
}

func GoLeanAddressFormat(message string, addr uintptr) (uintptr, string) {
	e := errorAddressString{msg: message, addr: addr}
	e.RuntimeError()
	return e.Addr(), e.Error()
}

func GoLeanPlainMarker(message string) { plainError(message).RuntimeError() }

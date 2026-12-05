package fmt

import (
	"errors"
	"io"
)

func GoLeanFmtScannerErrors(previous, mode int, message string) (int, string, bool) {
	given := errors.New(message)
	prior := errors.New("already set")
	var current error
	if previous == 4 {
		current = prior
	}
	var s *ss
	foreign := new(int)
	raise := func() {
		switch mode {
		case 1:
			s.error(given)
		case 2:
			s.errorString(message)
		case 3:
			panic(io.EOF)
		case 4:
			panic(given)
		case 5:
			panic(foreign)
		case 6:
			s.error(nil)
		case 7:
			s.error(io.EOF)
		}
	}
	recovered := func(call func()) (value any) {
		defer func() { value = recover() }()
		call()
		return
	}
	if mode == 1 || mode == 2 || mode == 6 || mode == 7 {
		wrapped, ok := recovered(raise).(scanError)
		if !ok {
			return -1, "", false
		}
		switch mode {
		case 1:
			ok = wrapped.err == given
		case 2:
			ok = wrapped.err != nil && wrapped.err != given && wrapped.err.Error() == message
		case 6:
			ok = wrapped.err == nil
		case 7:
			ok = wrapped.err == io.EOF
		}
		if !ok {
			return -1, "", false
		}
	}
	panicValue := recovered(func() {
		defer errorHandler(&current)
		raise()
	})
	if panicValue != nil && panicValue != given && panicValue != foreign {
		return -1, "", true
	}
	if (mode == 4 && panicValue != given) || (mode == 5 && panicValue != foreign) {
		return -1, "", panicValue != nil
	}
	escaped := panicValue != nil
	switch current {
	case nil:
		return 0, "", escaped
	case given:
		return 1, current.Error(), escaped
	case io.EOF:
		return 3, current.Error(), escaped
	case prior:
		return 4, "", escaped
	default:
		return 2, current.Error(), escaped
	}
}

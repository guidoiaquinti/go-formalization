package rand

import (
	"bytes"
	"fmt"
	"strconv"
	"strings"
)

type privateReadScript struct {
	words      []int64
	calls      int
	pos        *int8
	value      *int64
	startPos   int8
	startValue int64
	changed    bool
}

func (s *privateReadScript) Seed(int64) { panic("unexpected Seed") }

func (s *privateReadScript) Int63() int64 {
	if s.pos != nil && *s.pos != s.startPos || s.value != nil && *s.value != s.startValue {
		s.changed = true
	}
	index := s.calls
	s.calls++
	if index >= len(s.words) {
		panic("end of supplied words")
	}
	return s.words[index]
}

func callPrivateRead(dst []byte, src Source, value *int64, pos *int8) (count int, panicFound, nilError bool) {
	defer func() { panicFound = recover() != nil }()
	n, err := read(dst, src, value, pos)
	return n, false, err == nil
}

func GoLeanPrivateRead(kind int, seed int64, initialPos int8, initialValue int64,
	count int, prior byte, replies []int64) (string, error) {
	position, value := initialPos, initialValue
	posArg, valueArg := &position, &value
	if kind == 4 {
		posArg = nil
	}
	if kind == 5 {
		valueArg = nil
	}
	dst, expected := bytes.Repeat([]byte{prior}, count), bytes.Repeat([]byte{prior}, count)
	var source Source
	var actualRNG, expectedRNG *rngSource
	script := &privateReadScript{words: replies, pos: posArg, value: valueArg,
		startPos: initialPos, startValue: initialValue}
	switch kind {
	case 1:
		actualRNG, expectedRNG = newSource(seed), newSource(seed)
		source = actualRNG
	case 2:
	case 3:
		source = (*rngSource)(nil)
	default:
		source = script
	}
	actualCount, panicked, nilError := callPrivateRead(dst, source, valueArg, posArg)
	wantPos, wantVal, calls := initialPos, initialValue, 0
	wantPanic := posArg == nil || valueArg == nil
	if !wantPanic {
		for i := range expected {
			if wantPos == 0 {
				switch kind {
				case 1:
					wantVal = expectedRNG.Int63()
				case 2, 3:
					wantPanic = true
				default:
					if calls < len(replies) {
						wantVal = replies[calls]
					} else {
						wantPanic = true
					}
					calls++
				}
				if wantPanic {
					break
				}
				wantPos = 7
			}
			expected[i] = byte(wantVal & 255)
			wantVal >>= 8
			wantPos--
		}
	}
	if wantPanic {
		wantPos, wantVal = initialPos, initialValue
	}
	if panicked != wantPanic || (!panicked && (!nilError || actualCount != count)) ||
		!bytes.Equal(dst, expected) || position != wantPos || value != wantVal || calls != script.calls || script.changed {
		return "", fmt.Errorf("incorrect count, destination, transactional cursor or callback effects")
	}
	state := "-"
	if actualRNG != nil {
		if *actualRNG != *expectedRNG {
			return "", fmt.Errorf("incorrect generator transition")
		}
		state = fmt.Sprintf("%d,%d,%d", actualRNG.tap, actualRNG.feed, uint64(actualRNG.vec[actualRNG.feed]))
	} else if kind != 2 && kind != 3 {
		state = strconv.Itoa(script.calls)
	}
	size, savedPos, savedVal := "-", "-", "-"
	if !panicked {
		size = strconv.Itoa(actualCount)
	}
	if posArg != nil {
		savedPos = strconv.Itoa(int(position))
	}
	if valueArg != nil {
		savedVal = strconv.FormatInt(value, 10)
	}
	cells := make([]string, len(dst))
	for i, b := range dst {
		cells[i] = strconv.Itoa(int(b))
	}
	return strings.Join([]string{size, strings.Join(cells, ","), savedPos, savedVal, state}, ":"), nil
}

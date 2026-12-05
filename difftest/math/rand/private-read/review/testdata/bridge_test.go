package rand

type readReviewerSource struct {
	next func() int64
}

func (s readReviewerSource) Seed(int64) { panic("unexpected Seed") }

func (s readReviewerSource) Int63() int64 { return s.next() }

func GoLeanReviewPrivateRead() (baseline, earlyCommit, rollback, signed, nilPointers bool) {
	type operation func([]byte, Source, *int64, *int8) (int, error)
	marker := &struct{ witness string }{"script exhausted"}
	call := func(fn operation, dst []byte, src Source, value *int64, pos *int8) (payload any) {
		defer func() { payload = recover() }()
		fn(dst, src, value, pos)
		return nil
	}
	checkPanic := func(fn operation) bool {
		dst := [10]byte{0xcc, 0xcc, 0xcc, 0xcc, 0xcc, 0xcc, 0xcc, 0xcc, 0xcc, 0xcc}
		want := [10]byte{0xaa, 7, 6, 5, 4, 3, 2, 1, 0xcc, 0xcc}
		var pos int8 = 1
		var value int64 = 0xaa
		calls := 0
		committed := false
		source := readReviewerSource{next: func() int64 {
			committed = committed || pos != 1 || value != 0xaa
			calls++
			if calls == 1 {
				return 0x01020304050607
			}
			panic(marker)
		}}
		return call(fn, dst[:], source, &value, &pos) == marker &&
			!committed && pos == 1 && value == 0xaa && calls == 2 && dst == want
	}
	eager := func(dst []byte, src Source, val *int64, pos *int8) (int, error) {
		n, err := read(dst[:1], src, val, pos)
		if err != nil {
			return n, err
		}
		tail, err := read(dst[1:], src, val, pos)
		return n + tail, err
	}
	undo := func(dst []byte, src Source, val *int64, pos *int8) (int, error) {
		before := append([]byte(nil), dst...)
		defer func() {
			if payload := recover(); payload != nil {
				copy(dst, before)
				panic(payload)
			}
		}()
		return read(dst, src, val, pos)
	}

	value, pos := int64(-257), int8(2)
	var dst [2]byte
	n, err := read(dst[:], nil, &value, &pos)
	signed = n == 2 && err == nil && dst == [2]byte{255, 254} && pos == 0 && value == -1
	nilPointers = call(read, nil, nil, &value, nil) != nil &&
		call(read, nil, nil, nil, &pos) != nil
	return checkPanic(read), checkPanic(eager), checkPanic(undo), signed, nilPointers
}

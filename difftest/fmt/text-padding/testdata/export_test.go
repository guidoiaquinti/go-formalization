package fmt

func GoLeanFmtTextPadding(data string, width, prec, flags, capacity, n int) string {
	makeState := func() (fmt, *buffer) {
		buf := make(buffer, 1, capacity)
		buf[0] = ':'
		f := fmt{buf: &buf, wid: width, prec: prec, fmtFlags: fmtFlags{
			widPresent: flags&1 != 0, precPresent: flags&2 != 0, minus: flags&4 != 0, zero: flags&8 != 0,
		}}
		return f, &buf
	}
	f, b := makeState()
	f.writePadding(n)
	padded, capAfter := string(*b), cap(*b)
	run := func(apply func(*fmt)) string {
		f, b := makeState()
		apply(&f)
		return string((*b)[1:])
	}
	f, _ = makeState()
	return Sprintf("%d|%x|%x|%x|%x|%x|%x|%x|%x|%x", capAfter, padded,
		run(func(f *fmt) { f.pad([]byte(data)) }),
		run(func(f *fmt) { f.padString(data) }),
		run(func(f *fmt) { f.fmtBoolean(false) }),
		run(func(f *fmt) { f.fmtBoolean(true) }),
		f.truncate([]byte(data)), f.truncateString(data),
		run(func(f *fmt) { f.fmtS(data) }),
		run(func(f *fmt) { f.fmtBs([]byte(data)) }))
}

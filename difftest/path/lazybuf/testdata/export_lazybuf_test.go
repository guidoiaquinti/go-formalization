package path

type GoLeanLazybuf struct {
	buffer lazybuf
}

func GoLeanNewLazybuf(source string, storage []byte, written int) *GoLeanLazybuf {
	return &GoLeanLazybuf{buffer: lazybuf{s: source, buf: storage, w: written}}
}

func (b *GoLeanLazybuf) Index(i int) byte  { return b.buffer.index(i) }
func (b *GoLeanLazybuf) Append(value byte) { b.buffer.append(value) }
func (b *GoLeanLazybuf) String() string    { return b.buffer.string() }

func (b *GoLeanLazybuf) State() (string, []byte, int) {
	return b.buffer.s, b.buffer.buf, b.buffer.w
}

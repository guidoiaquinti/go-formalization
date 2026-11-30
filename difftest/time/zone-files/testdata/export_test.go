package time

func GoLeanZoneOpen(name string) (uintptr, error)               { return open(name) }
func GoLeanZoneRead(fd uintptr, buf []byte) (int, error)        { return read(fd, buf) }
func GoLeanZoneClose(fd uintptr)                                { closefd(fd) }
func GoLeanZonePreadn(fd uintptr, buf []byte, offset int) error { return preadn(fd, buf, offset) }
func GoLeanZoneReadFile(name string) ([]byte, error)            { return readFile(name) }

func GoLeanZoneFileSizeError(name string, err error) bool {
	e, ok := err.(fileSizeError)
	return ok && string(e) == name
}

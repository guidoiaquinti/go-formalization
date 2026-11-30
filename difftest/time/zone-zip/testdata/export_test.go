package time

func GoLeanLoadZoneZip(path, name string) ([]byte, error) {
	return loadTzinfoFromZip(path, name)
}

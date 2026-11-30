package time

// Observe the selected Android backend call without requiring Android's database.
func GoLeanZoneDispatch(mode int, source, name string, lookup func(string, string) ([]byte, error)) ([]byte, error) {
	previous := loadTzinfoFromTzdata
	loadTzinfoFromTzdata = lookup
	defer func() { loadTzinfoFromTzdata = previous }()
	if mode == 0 {
		return loadTzinfoFromDirOrZip(source, name)
	}
	return loadTzinfo(name, source)
}

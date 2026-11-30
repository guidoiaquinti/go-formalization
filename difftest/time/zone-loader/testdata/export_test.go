package time

import "sync"

func GoLeanLoadZone(public bool, name string, sources []string, embedded func(string) (string, error)) (*Location, error) {
	previous := loadFromEmbeddedTZData
	loadFromEmbeddedTZData = embedded
	defer func() { loadFromEmbeddedTZData = previous }()
	if !public {
		return loadLocation(name, sources)
	}
	oldSources, oldZone := platformZoneSources, zoneinfo
	platformZoneSources, zoneinfo = sources, nil
	zoneinfoOnce = sync.Once{}
	defer func() {
		platformZoneSources, zoneinfo = oldSources, oldZone
		zoneinfoOnce = sync.Once{}
	}()
	return LoadLocation(name)
}

func GoLeanZoneLoaderError(err error) string {
	switch err {
	case errBadData:
		return "malformed"
	case errLocation:
		return "invalid"
	}
	return ""
}

func GoLeanRegisterZoneSource(incoming func(string) (string, error), prior func(string) (string, error), name string) (string, error) {
	previous := loadFromEmbeddedTZData
	loadFromEmbeddedTZData = prior
	defer func() { loadFromEmbeddedTZData = previous }()
	registerLoadFromEmbeddedTZData(incoming)
	if loadFromEmbeddedTZData == nil {
		return "", nil
	}
	return loadFromEmbeddedTZData(name)
}

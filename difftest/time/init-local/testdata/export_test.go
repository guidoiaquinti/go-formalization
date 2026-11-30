package time

func GoLeanInitLocal(sources []string, prior int) (string, int) {
	oldLocal, oldSources, oldEmbedded := localLoc, platformZoneSources, loadFromEmbeddedTZData
	defer func() {
		localLoc, platformZoneSources, loadFromEmbeddedTZData = oldLocal, oldSources, oldEmbedded
	}()
	platformZoneSources, loadFromEmbeddedTZData = sources, nil
	if prior == 0 {
		localLoc = Location{}
	} else {
		localLoc = *FixedZone("previous", prior)
	}
	initLocal()
	copy := localLoc
	_, offset, _, _, _ := copy.lookup(0)
	return copy.name, offset
}

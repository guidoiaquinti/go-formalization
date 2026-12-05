package runtime

// This descriptor is confined to the test and never linked into PC metadata.
var goLeanInlineMarkerControl _func

func GoLeanInlineMarkerControl(entry uint32, name int32, mutation int) bool {
	descriptor := &goLeanInlineMarkerControl
	descriptor.entryOff, descriptor.nameOff = entry, name
	switch mutation {
	case 1:
		return int32(descriptor.entryOff) < 0
	case 2:
		return uint16(descriptor.entryOff) == 0xffff
	case 3:
		return descriptor.entryOff == 0xfffffffe
	case 4:
		return descriptor.nameOff == -1
	default:
		return descriptor.isInlined()
	}
}

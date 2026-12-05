package runtime

// This test-only descriptor is never registered in the runtime's metadata.
var goLeanInlineFixture _func

func GoLeanFunctionInlined(offset uint32) bool {
	goLeanInlineFixture.entryOff = offset
	return goLeanInlineFixture.isInlined()
}

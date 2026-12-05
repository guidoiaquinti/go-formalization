package runtime

import "unsafe"

var goLeanPCDataFixture struct {
	header   _func
	offsets  [8]uint32
	funcdata [2]uint32
}

func GoLeanPCDataStart(count, index uint32, offsets [8]uint32) uint32 {
	if index >= count || count > uint32(len(offsets)) {
		panic("invalid fixture index")
	}
	fixture := &goLeanPCDataFixture
	if unsafe.Offsetof(fixture.header.nfuncdata)+unsafe.Sizeof(fixture.header.nfuncdata) != unsafe.Offsetof(fixture.offsets) {
		panic("unexpected fixture layout")
	}
	fixture.header.npcdata = count
	fixture.header.nfuncdata = 2
	fixture.offsets = offsets
	return pcdatastart(funcInfo{_func: &fixture.header}, index)
}

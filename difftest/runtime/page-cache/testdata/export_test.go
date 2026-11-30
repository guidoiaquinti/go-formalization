package runtime

func GoLeanPageCacheProfile() (uint64, uint64) { return pageSize, uint64(pageCachePages) }

func GoLeanPageCache(base, free, scavenged, pages uint64) (bool, [2][5]uint64) {
	c := pageCache{base: uintptr(base), cache: free, scav: scavenged}
	first, second := c, c
	a, s := first.alloc(uintptr(pages))
	b, t := second.allocN(uintptr(pages))
	return c.empty(), [2][5]uint64{
		{uint64(a), uint64(s), uint64(first.base), first.cache, first.scav},
		{uint64(b), uint64(t), uint64(second.base), second.cache, second.scav},
	}
}

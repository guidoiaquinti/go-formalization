package reflect

// GoLeanDeepValueEqual exposes the private helper with a fresh visit map.
func GoLeanDeepValueEqual(a, b Value) bool { return deepValueEqual(a, b, make(map[visit]bool)) }

package runtime

func GoLeanFunctionPackagePath(pc uintptr) (name, path string, raised any) {
	info := findfunc(pc)
	name = funcNameForPrint(funcname(info))
	defer func() { raised = recover() }()
	path = funcpkgpath(info)
	return
}

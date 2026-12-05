package abi

func GoLeanArrayDescriptorSizes(t *ArrayType) (int, int) { return t.descriptorSizes() }
func GoLeanChanDescriptorSizes(t *ChanType) (int, int)   { return t.descriptorSizes() }
func GoLeanFuncDescriptorSizes(t *FuncType) (int, int)   { return t.descriptorSizes() }

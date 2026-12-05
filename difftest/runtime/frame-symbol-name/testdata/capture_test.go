package runtime

func GoLeanFrameSymbolName(frame Frame) string {
	return runtime_FrameSymbolName(&frame)
}

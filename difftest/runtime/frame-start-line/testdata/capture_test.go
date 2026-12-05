package runtime

func GoLeanFrameStartLineSynthetic(start, current int) int {
	frame := Frame{startLine: start, Line: current, Function: "fixture.frame"}
	return runtime_FrameStartLine(&frame)
}

func GoLeanFrameStartLineNative(frame Frame) int {
	return runtime_FrameStartLine(&frame)
}

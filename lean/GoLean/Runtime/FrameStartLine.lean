namespace GoLean.Runtime.FrameStartLine

structure FrameLines where
  start : Int
  current : Int

/-- Selects the recorded declaration line from a present frame. -/
def startLine (frame : FrameLines) : Int :=
  frame.start

theorem startLine_exact (start current : Int) :
    startLine ⟨start, current⟩ = start := rfl

end GoLean.Runtime.FrameStartLine

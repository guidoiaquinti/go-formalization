import GoDiff.Math.Bits.Tuple
import GoLean.Runtime.FrameStartLine

open GoLean.Runtime.FrameStartLine

def main : IO Unit := runTuple fun row => do
  let [start, current] := row | throw (IO.userError "incomplete frame line profile")
  return toString (startLine ⟨start, current⟩)

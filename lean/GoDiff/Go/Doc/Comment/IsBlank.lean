import GoLean.Go.Doc.Comment.IsBlank
import GoDiff.Math.Bits.Tuple

def main : IO Unit := runTuple fun fields => do
  let 0 :: input := fields | throw (IO.userError "expected zero marker and string bytes")
  let bytes ← input.mapM (wordInput 8)
  return toString (GoLean.Go.Doc.Comment.isBlank bytes)

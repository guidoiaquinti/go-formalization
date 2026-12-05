import GoLean.Go.Doc.Comment.IsHeading
import GoDiff.Math.Bits.Tuple

def main : IO Unit := runTuple fun fields => do
  let _ :: input := fields | throw (IO.userError "expected result marker and string bytes")
  let bytes ← input.mapM (wordInput 8)
  return toString (GoLean.Go.Doc.Comment.isHeading bytes)

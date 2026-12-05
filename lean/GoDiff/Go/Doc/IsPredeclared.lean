import GoLean.Go.Doc.IsPredeclared
import GoDiff.Math.Bits.Tuple

def main : IO Unit := runTuple fun fields => do
  let 0 :: fields := fields | throw (IO.userError "expected a zero marker followed by name bytes")
  let bytes ← fields.mapM (wordInput 8)
  return toString (GoLean.Go.Doc.isPredeclared (bytes.map BitVec.toNat))

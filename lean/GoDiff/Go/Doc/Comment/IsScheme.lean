import GoLean.Go.Doc.Comment.IsScheme
import GoDiff.Math.Bits.Tuple

def main : IO Unit := runTuple fun fields => do
  let _ :: input := fields | throw (IO.userError "expected result marker and string bytes")
  let bytes ← input.mapM (wordInput 8)
  return toString (GoLean.Go.Doc.Comment.isScheme (bytes.map (fun b => UInt8.ofNat b.toNat)))

import GoDiff.Math.Bits.Tuple
import GoLean.Go.Doc.Synopsis

open GoLean.Go.Doc

def main : IO Unit := runTuple fun row => do
  let 0 :: raw := row | throw (IO.userError "expected marker followed by comment bytes")
  let bytes ← raw.mapM (wordInput 8)
  return "bytes:" ++ String.intercalate "," ((firstSentence bytes).map fun b => toString b.toNat)

import GoLean.Go.Doc.IsTest
import GoDiff.Math.Bits.Tuple

def main : IO Unit := runTuple fun row => do
  let length :: raw := row | throw (IO.userError "expected prefix length and raw bytes")
  let bytes ← raw.mapM (wordInput 8)
  return toString (GoLean.Go.Doc.isTest (bytes.drop length.toNat) (bytes.take length.toNat))

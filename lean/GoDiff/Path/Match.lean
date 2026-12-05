import GoLean.Path.Match
import GoDiff.Math.Bits.Tuple

def main : IO Unit := runTuple fun row => do
  let length :: raw := row | throw (IO.userError "expected pattern length and bytes")
  let bytes ← raw.mapM (wordInput 8)
  let (matched, bad) := GoLean.Path.matchPath (bytes.take length.toNat) (bytes.drop length.toNat)
  return s!"{matched}:{bad}"

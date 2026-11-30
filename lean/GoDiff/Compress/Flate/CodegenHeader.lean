import GoLean.Compress.Flate.CodegenHeader
import GoDiff.Math.Bits.Tuple

open GoLean.Compress.Flate

def main : IO Unit := runTuple fun row => do
  if row.length != 38 then throw (IO.userError "expected 19 frequencies and 19 codes")
  let frequencies ← (row.take 19).mapM (wordInput 16)
  let codes ← (row.drop 19).mapM (wordInput 32)
  let (cost, count) := headerSize frequencies codes
  let .value size := cost | throw (IO.userError "unexpected incomplete code table")
  return s!"{codegens frequencies} {size} {count}"

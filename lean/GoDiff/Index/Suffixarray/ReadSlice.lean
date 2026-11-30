import GoLean.Index.Suffixarray.ReadSlice
import GoDiff.Math.Bits.Tuple

open GoLean.Index.Suffixarray

def main : IO Unit := runTuple fun fields => do
  let maxIndex :: size :: raw := fields |
    throw (IO.userError "expected maximum index and chunk size")
  let chunk ← (raw.take size.toNat).mapM (wordInput 8)
  let slots := (raw.drop size.toNat).map Int.toNat
  let (count, result) := readSlice chunk slots maxIndex.toNat
  return String.intercalate " " ((count :: result).map toString)

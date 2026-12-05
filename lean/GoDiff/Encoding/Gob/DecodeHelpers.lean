import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Gob.DecodeHelpers

open GoLean.Encoding.Gob

def main : IO Unit := runTuple fun row => do
  match row with
  | [0, k, a, b, j, x, y] =>
    return toString (decoderCompatibleType ⟨k.toNat,a.toNat,b.toNat⟩ ⟨j.toNat,x.toNat,y.toNat⟩)
  | 1 :: bytes =>
    let some (value, remaining) := decoderDecodeSingle (bytes.map Int.toNat) |
      throw (IO.userError "incomplete canonical singleton")
    return s!"{value} {remaining}"
  | _ => throw (IO.userError "invalid Gob helper profile")

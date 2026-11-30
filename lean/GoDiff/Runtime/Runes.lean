import GoLean.Runtime.Runes
import GoDiff.Math.Bits.Tuple

open GoLean.Runtime.Runes

private def values (xs : List Nat) : String := String.intercalate "," (xs.map toString)

def main : IO Unit := runTuple fun row => do
  match row with
  | 0 :: scratch :: offset :: raw =>
    let data := raw.map Int.toNat
    let (r, p) := decoderune data (BitVec.ofInt 64 offset)
    let (runes, uses) := stringtoslicerune (scratch != 0) data
    return s!"{countrunes data}|{r}:{p.toNat}|{uses}:{values runes}"
  | [1, value] =>
    let packet := encoderune (BitVec.ofInt 32 value).toInt
    return s!"{values packet}|{values (intstring value)}"
  | 2 :: scratch :: runes =>
    let (data, uses) := slicerunetostring (scratch != 0) runes
    return s!"{uses}:{values data}"
  | _ => throw (IO.userError "invalid runtime rune fixture")

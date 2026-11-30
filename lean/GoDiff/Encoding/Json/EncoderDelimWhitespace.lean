import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.EncoderDelimWhitespace

open GoLean.Encoding.Json
open GoLean.Encoding.Json.TokenStack

def main : IO Unit := runTuple fun row => do
  let phase :: depth :: flags :: leading :: indent :: extra := row | throw (IO.userError "missing encoder metadata")
  let state := #[0, 1, 0, 1, 0x8000000000000000, 0x8000000000000001,
    0x8000000000000002][phase.toNat]!
  let m : Machine := { stack := List.replicate depth.toNat 0, last := BitVec.ofNat 64 state }
  let has := fun bit : Nat => flags.toNat &&& bit != 0
  if let [next] := extra then
    let leading := List.replicate leading.toNat 32
    let indent := List.replicate indent.toNat 9
    let out := [255, 0]
    let spaced := appendEncoderWhitespace m (BitVec.ofInt 8 next) (has 1) (has 2) (has 4)
      out leading indent
    let indented := appendEncoderIndent out leading indent (depth - 1)
    let wire := fun bs : List Nat => String.intercalate "," (bs.map toString)
    return wire spaced ++ "|" ++ wire indented
  return toString (countEncoderDelimWhitespace m (has 1) (has 2) (has 4) leading.toNat indent.toNat)

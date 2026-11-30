import GoLean.Go.Types.ValidName
import GoLean.Strings.IndexRune
import GoDiff.Math.Bits.Tuple

open GoLean.Go.Types.ValidName

private def classify (rune : Nat) : Char :=
  let bytes := GoLean.Strings.encodeRune rune
  let first := if isValidName bytes then 1 else 0
  let later := if isValidName (95 :: bytes) then 2 else 0
  Char.ofNat (48 + first + later)

def main : IO Unit := runTuple fun row => do
  match row with
  | [0,start,count] =>
    return String.ofList ((List.range count.toNat).map fun i => classify (start.toNat + i))
  | 1 :: bytes => return toString (isValidName (bytes.map Int.toNat))
  | _ => throw (IO.userError "invalid name fixture")

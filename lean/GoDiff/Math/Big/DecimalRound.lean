import GoLean.Math.Big.DecimalRound
import GoDiff.Math.Bits.Tuple

open GoLean.Math.Big.DecimalRound

private def wire (bytes : List Nat) : String :=
  String.intercalate "," (bytes.map toString)

private def state (x : Decimal) : String :=
  s!"{x.used}:{x.exponent}:{wire x.backing}"

def main : IO Unit := runTuple fun row => do
  let exponent :: n :: raw := row | throw (IO.userError "expected decimal rounding input")
  let digits := raw.map Int.toNat
  let tailBytes := [0, 255]
  let original := ⟨digits ++ tailBytes, digits.length, exponent⟩
  let zeros := if exponent % 2 == 0 then [] else [48, 48]
  let untrimmed : Decimal := ⟨digits ++ zeros ++ tailBytes, digits.length + zeros.length, exponent⟩
  let towardUp := if 0 ≤ n && n.toNat < original.used then
    toString (shouldRoundUp original n.toNat) else "-"
  let prefixBytes := if exponent % 2 == 0 then [] else tailBytes ++ digits
  return String.intercalate "|" [
    wire (render original), toString (atDigit original n), towardUp,
    state (round original n), state (roundUp original n), state (roundDown original n),
    state (trim untrimmed), wire (appendZeros prefixBytes n)]

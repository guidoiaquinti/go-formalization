import GoLean.Time.ParseComponents
import GoDiff.Math.Bits.Tuple

open GoLean.Time

private def wire (s : List Nat) := String.intercalate "," (s.map toString)

private def takeWire (r : Option (Nat × List Nat)) (fallback : List Nat) : String :=
  match r with
  | none => "bad:" ++ wire fallback
  | some (n, rest) => s!"{n}:{wire rest}"

def main : IO Unit := runTuple fun row => do
  let width :: index :: sep :: fixed :: raw := row | throw (IO.userError "expected parser fields")
  let s := raw.map Int.toNat
  let take2 := takeWire (takeNumber2 s (fixed != 0)) s
  let take3 := takeWire (takeNumber3 s (fixed != 0)) s
  let leading := takeWire (leadingInteger s) []
  let digit := (numeralAt s index).map toString |>.getD "panic"
  let integer := (parseInteger width.toNat s).map toString |>.getD "bad"
  return s!"{digit}|{delimiterByte sep.toNat}|{wire (trimLeadingSpaces s)}|{take2}|{take3}|{leading}|{integer}"

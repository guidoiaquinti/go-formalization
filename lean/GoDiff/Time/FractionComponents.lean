import GoLean.Time.FractionComponents
import GoDiff.Math.Bits.Tuple

open GoLean.Time

private def wire (s : List Nat) := String.intercalate "," (s.map toString)

private def nanoWire : NanosecondValue → String
  | .ok value => s!"ok:{value}"
  | .negative value => s!"negative:{value}"
  | .badDelimiter => "delimiter"
  | .badInteger => "integer"
  | .panic => "panic"

def main : IO Unit := runTuple fun row => do
  let width :: code :: digits :: sep :: count :: raw := row | throw (IO.userError "expected fraction fields")
  let width := width.toNat
  let code := BitVec.ofInt width code
  let digits := BitVec.ofInt width digits
  let input := raw.map Int.toNat
  let (value, scale, suffix) := leadingFraction input
  return s!"{(packFractionFormat code digits sep).toInt}|{fractionDigits code}|{fractionSeparator code}|{value}:{scale.toBits}:{wire suffix}|{nanoWire (parseNanoseconds width input count)}"

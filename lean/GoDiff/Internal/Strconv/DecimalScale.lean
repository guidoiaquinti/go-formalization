import GoLean.Internal.Strconv.DecimalScale
import GoDiff.Math.Bits.Tuple

open GoLean.Internal.Strconv.DecimalScale
open GoLean.Internal.Strconv.DecimalText (Decimal)

private def wire (d : Decimal) : String :=
  let digits := (d.digits.take d.count).map (fun b => Char.ofNat b)
  s!"{d.count},{d.point},{d.negative},{d.truncated},{String.ofList digits}"

def main : IO Unit := runTuple fun row => do
  let width :: distance :: short :: dp :: negative :: trunc :: count :: split :: hexCount :: raw := row
    | throw (IO.userError "expected decimal scaling fixture")
  let data := raw.map Int.toNat
  let digits := data.take count.toNat
  let left := (data.drop count.toNat).take split.toNat
  let right := (data.drop (count.toNat + split.toNat)).take hexCount.toNat
  let input := data.drop (count.toNat + split.toNat + hexCount.toNat)
  let original : Decimal := ⟨digits, count.toNat, dp, negative != 0, trunc != 0⟩
  let nonzero := if digits.isEmpty then { original with digits := [49], count := 1 } else original
  let outcome := set original input
  return String.intercalate "|" [
    toString (prefixIsLessThan left right), wire (leftShift nonzero short.toNat),
    wire (rightShift original short.toNat), wire (shift original width.toNat distance),
    s!"{outcome.2}:{wire outcome.1}"]

import GoLean.Internal.Strconv.DecimalText
import GoLean.Strconv.QuoteRune
import GoDiff.Math.Bits.Tuple

open GoLean.Internal.Strconv.DecimalText

private def encode (bytes : List Nat) : String :=
  "x" ++ String.ofList (bytes.flatMap fun byte =>
    (GoLean.Strconv.QuoteRune.hexDigits 2 byte).map Char.ofNat)

def main : IO Unit := runTuple fun row => do
  let point :: negative :: truncated :: start :: length :: data := row
    | throw (IO.userError "expected decimal state and zero-fill window")
  let raw ← data.mapM fun byte => (·.toNat) <$> wordInput 8 byte
  let number : Decimal := ⟨raw ++ [17, 255], raw.length, point, negative == 1, truncated == 1⟩
  let narrowed := trim number
  let (written, backing) := digitZero number.digits start.toNat length.toNat
  return s!"{encode (decimalString number)} {narrowed.count} {narrowed.point} {written} {encode backing}"

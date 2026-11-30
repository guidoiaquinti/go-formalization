import GoLean.Internal.Strconv.DecimalRound
import GoLean.Strconv.QuoteRune
import GoDiff.Math.Bits.Tuple

open GoLean.Internal.Strconv.DecimalRound
open GoLean.Internal.Strconv.DecimalText (Decimal)

private def encode (number : Decimal) : String :=
  let bytes := String.ofList (number.digits.flatMap fun byte =>
    (GoLean.Strconv.QuoteRune.hexDigits 2 byte).map Char.ofNat)
  s!"{number.count}:{number.point}:x{bytes}"

def main : IO Unit := runTuple fun row => do
  let point :: cut :: truncated :: value :: bytes := row
    | throw (IO.userError "expected point, cut, truncation, integer, and digits")
  let raw ← bytes.mapM fun byte => (·.toNat) <$> wordInput 8 byte
  let data := raw ++ List.replicate (20 - raw.length) 165
  let number : Decimal := ⟨data, raw.length, point, false, truncated == 1⟩
  let value ← wordInput 64 value
  return String.intercalate " " [
    encode (assign number value), toString (shouldRoundUp number cut),
    encode (roundDown number cut), encode (roundUp number cut), encode (round number cut),
    toString (roundedInteger number).toNat
  ]

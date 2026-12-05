import GoDiff.Math.Bits.Tuple
import GoLean.Fmt.TextQuote

open GoLean.Fmt

def main : IO Unit := runTuple fun row => do
  let width :: prec :: flags :: bytes := row
    | throw (IO.userError "expected fmt quoted text input")
  let bit := flags.toNat.testBit
  let opts : TextOptions :=
    ⟨if bit 0 then some width else none, if bit 1 then some prec else none, bit 2, bit 3⟩
  let data := fmtQ opts (bit 4) (bit 5) (bytes.map Int.toNat)
  let digits := "0123456789abcdef".toList.toArray
  return String.ofList ((58 :: data).flatMap fun byte => [digits[byte/16]!, digits[byte%16]!])

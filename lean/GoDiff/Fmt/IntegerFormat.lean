import GoDiff.Math.Bits.Tuple
import GoLean.Fmt.IntegerFormat

open GoLean.Fmt

def main : IO Unit := runTuple fun row => do
  let [value, width, prec, verb, flags] := row
    | throw (IO.userError "expected fmt integer format input")
  let bits ← wordInput 64 value
  let bit := flags.toNat.testBit
  let opts : TextOptions :=
    ⟨if bit 0 then some width else none, if bit 1 then some prec else none, bit 2, bit 3⟩
  let (text, zero) :=
    fmtInteger opts verb.toNat (bit 4) (bit 5) (bit 6) (bit 7) (UInt64.ofNat bits.toNat)
  let digits := "0123456789abcdef".toList.toArray
  let hex := fun bytes : List Nat =>
    String.ofList ((58 :: bytes).flatMap fun byte => [digits[byte/16]!, digits[byte%16]!])
  let encodeHex := fun leading =>
    let (bytes, sharp, zero) := ppFmt0x64 opts (bit 5) (bit 6) (bit 7) leading (UInt64.ofNat bits.toNat)
    hex bytes ++ "|" ++ toString sharp ++ "|" ++ toString zero
  return String.intercalate "|" [hex text, toString zero, encodeHex false, encodeHex true]

import GoDiff.Math.Bits.Tuple
import GoLean.Fmt.FloatFormat

open GoLean.Fmt

def main : IO Unit := runTuple fun row => do
  let [word, imaginary, size, verb, width, prec, flags] := row
    | throw (IO.userError "expected fmt float format input")
  let bits ← wordInput 64 word
  let imagBits ← wordInput 64 imaginary
  let bit := flags.toNat.testBit
  let opts : TextOptions :=
    ⟨if bit 0 then some width else none, if bit 1 then some prec else none, bit 2, bit 3⟩
  let (normalized, precDefault) := (floatVerb verb.toNat).getD (103, -1)
  let output := fmtFloat opts bits size normalized precDefault (bit 4) (bit 5) (bit 6)
  let plus := bit 4 && verb != 118
  let sharp := bit 6 && verb != 118
  let printed := ppFmtFloat opts bits size verb.toNat plus (bit 5) sharp
  let (complex, savedPlus) := ppFmtComplex opts bits imagBits size verb.toNat plus (bit 5) sharp
  let digits := "0123456789abcdef".toList.toArray
  let hex := fun bytes : List Nat =>
    String.ofList ((58 :: bytes).flatMap fun byte => [digits[byte/16]!, digits[byte%16]!])
  return String.intercalate "|" [hex output, hex printed, hex complex, toString savedPlus]

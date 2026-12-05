import GoDiff.Math.Bits.Tuple
import GoLean.Fmt.BoolDispatch

open GoLean.Fmt

def main : IO Unit := runTuple fun row => do
  let [value, width, prec, verb, flags, mode] := row
    | throw (IO.userError "expected fmt boolean dispatch input")
  let bit := flags.toNat.testBit
  let opts : TextOptions :=
    ⟨if bit 0 then some width else none, if bit 1 then some prec else none, bit 2, bit 3⟩
  let text := ppFmtBool opts (value != 0) (Char.ofNat verb.toNat) (mode != 2)
  let digits := "0123456789abcdef".toList.toArray
  return String.ofList ((58 :: text).flatMap fun byte => [digits[byte/16]!, digits[byte%16]!])

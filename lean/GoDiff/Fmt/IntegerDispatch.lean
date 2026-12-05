import GoDiff.Math.Bits.Tuple
import GoLean.Fmt.IntegerDispatch

open GoLean.Fmt

def main : IO Unit := runTuple fun row => do
  let [value, width, prec, verb, flags] := row
    | throw (IO.userError "expected fmt integer dispatch input")
  let bits ← wordInput 64 value
  let bit := flags.toNat.testBit
  let opts : TextOptions :=
    ⟨if bit 0 then some width else none, if bit 1 then some prec else none, bit 2, bit 3⟩
  let verb := Char.ofNat verb.toNat
  let plus := bit 5 && verb != 'v'
  let sharp := bit 7 && verb != 'v'
  let sharpV := bit 7 && verb == 'v'
  let text := ppFmtInteger opts verb (bit 4) plus (bit 6) sharp sharpV (UInt64.ofNat bits.toNat)
  let hexDigits := "0123456789abcdef".toList.toArray
  return String.ofList ((58 :: text).flatMap fun byte => [hexDigits[byte/16]!, hexDigits[byte%16]!])

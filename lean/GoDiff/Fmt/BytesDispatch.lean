import GoDiff.Math.Bits.Tuple
import GoLean.Fmt.BytesDispatch

open GoLean.Fmt

def main : IO Unit := runTuple fun row => do
  let width :: prec :: flags :: verb :: bytes := row
    | throw (IO.userError "expected fmt byte-slice dispatch input")
  let bit := flags.toNat.testBit
  let opts : TextOptions :=
    ⟨if bit 0 then some width else none, if bit 1 then some prec else none, bit 2, bit 3⟩
  let verb := Char.ofNat verb.toNat
  let data := if bit 7 then none else some (bytes.map Int.toNat)
  let output := ppFmtBytes opts verb (bit 4 && verb != 'v') (bit 5 && verb != 'v')
    (bit 6) (bit 4 && verb == 'v') data "[]byte"
  let digits := "0123456789abcdef".toList.toArray
  return String.ofList ((58 :: output).flatMap fun byte => [digits[byte/16]!, digits[byte%16]!])

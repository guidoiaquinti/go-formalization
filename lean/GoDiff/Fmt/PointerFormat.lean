import GoDiff.Math.Bits.Tuple
import GoLean.Fmt.PointerFormat

open GoLean.Fmt

def main : IO Unit := runTuple fun row => do
  let [address, kind, verb, width, prec, flags] := row
    | throw (IO.userError "expected fmt pointer input")
  let bits ← wordInput 64 address
  let bit := flags.toNat.testBit
  let opts : TextOptions :=
    ⟨if bit 0 then some width else none, if bit 1 then some prec else none, bit 2, bit 3⟩
  let verb := Char.ofNat verb.toNat
  let name := #["*int", "chan int", "func()", "map[int]int", "[]int", "unsafe.Pointer", "bool"][kind.toNat]!
  let address := if kind == 6 then none else some (UInt64.ofNat bits.toNat)
  let diagnostic := ("%!" ++ String.singleton verb ++ "(bool=true)").toUTF8.data.toList.map UInt8.toNat
  let text := ppFmtPointer opts verb (bit 5 && verb != 'v') (bit 6)
    (bit 4 && verb != 'v') (bit 4 && verb == 'v') address name diagnostic
  let digits := "0123456789abcdef".toList.toArray
  return String.ofList ((58 :: text).flatMap fun byte => [digits[byte/16]!, digits[byte%16]!])

import GoDiff.Math.Bits.Tuple
import GoLean.Fmt.PrintValue

open GoLean.Fmt

def main : IO Unit := runTuple fun row => do
  let [kind, n, verb, flags] := row
    | throw (IO.userError "expected fmt reflect print input")
  let v : ReflectedPrintValue := .integer n
  let structureValue : ReflectedPrintValue :=
    .struct "fmt.goleanPrintStruct" [("N", v), ("Text", .string "界"), ("Extra", .interface "interface {}" none)]
  let value : ReflectedPrintValue := match kind.toNat with
    | 0 => .invalid
    | 1 => .sequence "[]int" none
    | 2 => .sequence "[]int" (some [v, .integer (-n)])
    | 3 => .map "map[string]int" none
    | 4 => .map "map[string]int" (some [("a", v), ("z", .integer (-n))])
    | 5 => structureValue
    | 6 => .topPointer structureValue
    | 7 => .interface "interface {}" none
    | 8 => .interface "interface {}" (some v)
    | 9 => .nilPointer "*int"
    | _ => .byteArray "[3]uint8" [n.toNat % 256, 65, 255]
  let text := ppPrintValue (Char.ofNat verb.toNat) (flags.toNat.testBit 0)
    (flags.toNat.testBit 1) value 0 12
  let digits := "0123456789abcdef".toList.toArray
  return String.ofList ((58 :: text).flatMap fun byte => [digits[byte/16]!, digits[byte%16]!])

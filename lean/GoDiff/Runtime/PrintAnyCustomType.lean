import GoDiff.Math.Bits.Tuple
import GoLean.Runtime.PrintAnyCustomType

open GoLean.Runtime.PrintAnyCustomType

private def readScalar (tag : Int) (payload : List Int) : IO Scalar := do
  match tag, payload with
  | 0, bytes => return .text (← bytes.mapM (wordInput 8))
  | 1, [value] => return .boolean (value == 1)
  | 2, [value] => return .signed value
  | 3, [value] => return .unsigned value.toNat
  | 4, [value] => return .uintptr value.toNat
  | 5, [bits] => return .float32 (← wordInput 32 bits)
  | 6, [bits] => return .float64 (← wordInput 64 bits)
  | 7, [re, im] => return .complex64 (← wordInput 32 re) (← wordInput 32 im)
  | 8, [re, im] => return .complex128 (← wordInput 64 re) (← wordInput 64 im)
  | _, _ => throw (IO.userError "invalid named scalar")

def main : IO Unit := runTuple fun row => do
  let tag :: length :: data := row | throw (IO.userError "expected scalar tag and name bytes")
  let value ← readScalar tag (data.drop length.toNat)
  let output := printanycustomtype ((data.take length.toNat).map Int.toNat) value
  return String.intercalate " " (toString output.length :: output.map toString)

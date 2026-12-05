import GoDiff.Math.Bits.Tuple
import GoLean.Reflect.CvtStringRunes

open GoLean.Reflect

def main : IO Unit := runTuple fun row => do
  let target :: readOnly :: input := row
    | throw (IO.userError "expected target, permissions and string bytes")
  let result := cvtStringRunes (input.map Int.toNat) target.toNat (readOnly == 1)
  let bits := s!"{result.target} {if result.readOnly then 1 else 0} {if result.addressable then 1 else 0} {if result.nilSlice then 1 else 0}"
  return bits ++ String.join (result.runes.map fun rune => " " ++ toString rune)

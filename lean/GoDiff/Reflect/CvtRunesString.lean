import GoDiff.Math.Bits.Tuple
import GoLean.Reflect.CvtRunesString

open GoLean.Reflect

def main : IO Unit := runTuple fun row => do
  let target :: readOnly :: nilSlice :: input := row
    | throw (IO.userError "expected target, permissions and rune slice")
  let source := if nilSlice == 1 then none else some input
  let result := cvtRunesString source target.toNat (readOnly == 1)
  let bits := s!"{result.target} {if result.readOnly then 1 else 0} {if result.addressable then 1 else 0}"
  return bits ++ String.join (result.bytes.map fun byte => " " ++ toString byte)

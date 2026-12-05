import GoDiff.Math.Bits.Tuple
import GoLean.Reflect.CvtBytesString

open GoLean.Reflect

def main : IO Unit := runTuple fun row => do
  let target :: readOnly :: nilSlice :: input := row
    | throw (IO.userError "expected target, permissions and byte slice")
  let source := if nilSlice == 1 then none else some (input.map (fun b => b.toNat.toUInt8))
  let result := cvtBytesString source target.toNat (readOnly == 1)
  let bits := s!"{result.target} {if result.readOnly then 1 else 0} {if result.addressable then 1 else 0}"
  return bits ++ String.join (result.bytes.map fun byte => " " ++ toString byte.toNat)

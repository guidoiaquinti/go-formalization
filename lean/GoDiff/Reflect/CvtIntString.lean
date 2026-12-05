import GoDiff.Math.Bits.Tuple
import GoLean.Reflect.CvtIntString

open GoLean.Reflect

def main : IO Unit := runTuple fun row => do
  let [x, target, readOnly] := row | throw (IO.userError "expected signed value and conversion metadata")
  let result := cvtIntString x target.toNat (readOnly == 1)
  let bits := s!"{result.target} {if result.readOnly then 1 else 0} {if result.addressable then 1 else 0}"
  return bits ++ String.join (result.bytes.map fun byte => " " ++ toString byte)

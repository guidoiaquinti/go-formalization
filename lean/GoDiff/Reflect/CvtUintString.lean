import GoDiff.Math.Bits.Tuple
import GoLean.Reflect.CvtUintString

open GoLean.Reflect

def main : IO Unit := runTuple fun row => do
  let [x, target, readOnly] := row | throw (IO.userError "expected unsigned value and conversion metadata")
  let result := cvtUintString x.toNat target.toNat (readOnly == 1)
  let bits := s!"{result.target} {if result.readOnly then 1 else 0} {if result.addressable then 1 else 0}"
  return bits ++ String.join (result.bytes.map fun byte => " " ++ toString byte)

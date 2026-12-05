import GoDiff.Math.Bits.Tuple
import GoLean.Reflect.MakeFloat32

open GoLean.Reflect

def main : IO Unit := runTuple fun row => do
  let [target, readOnly, input] := row
    | throw (IO.userError "expected target, permissions and binary32 word")
  let result := makeFloat32 (readOnly == 1) (BitVec.ofNat 32 input.toNat) target.toNat
  return s!"{result.target} {result.flags} {result.word.toNat}"

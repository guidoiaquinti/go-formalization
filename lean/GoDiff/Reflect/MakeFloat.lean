import GoDiff.Math.Bits.Tuple
import GoLean.Reflect.MakeFloat

open GoLean.Reflect

def main : IO Unit := runTuple fun row => do
  let [target, readOnly, size, input] := row
    | throw (IO.userError "expected target, permissions, size and binary64 word")
  let result := makeFloat (readOnly == 1) (BitVec.ofNat 64 input.toNat) size.toNat target.toNat
  return s!"{result.target} {result.flags} {(result.word.map toString).getD "NaN"}"

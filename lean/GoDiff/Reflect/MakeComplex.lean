import GoDiff.Math.Bits.Tuple
import GoLean.Reflect.MakeComplex

open GoLean.Reflect

def main : IO Unit := runTuple fun row => do
  let [target, readOnly, size, re, im] := row
    | throw (IO.userError "expected target, permissions, size and two binary64 words")
  let result := makeComplex (readOnly == 1) (BitVec.ofNat 64 re.toNat) (BitVec.ofNat 64 im.toNat)
    size.toNat target.toNat
  let real := (result.realWord.map toString).getD "NaN"
  let imag := (result.imagWord.map toString).getD "NaN"
  return s!"{result.target} {result.flags} {real} {imag}"

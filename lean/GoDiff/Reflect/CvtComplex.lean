import GoDiff.Math.Bits.Tuple
import GoLean.Reflect.CvtComplex

open GoLean.Reflect

def main : IO Unit := runTuple fun row => do
  let [target, readOnly, kind, size, re, im] := row
    | throw (IO.userError "expected types, permissions and two complex component words")
  let some result := cvtComplex (readOnly == 1) kind.toNat re.toNat im.toNat size.toNat target.toNat
    | throw (IO.userError "expected complex source")
  return s!"{result.target} {result.flags} {(result.realWord.map toString).getD "NaN"} {(result.imagWord.map toString).getD "NaN"}"

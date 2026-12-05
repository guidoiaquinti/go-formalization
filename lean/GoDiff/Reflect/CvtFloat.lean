import GoDiff.Math.Bits.Tuple
import GoLean.Reflect.CvtFloat

open GoLean.Reflect

def main : IO Unit := runTuple fun row => do
  let [target, readOnly, kind, size, input] := row
    | throw (IO.userError "expected types, permissions and source word")
  let some result := cvtFloat (readOnly == 1) kind.toNat input.toNat size.toNat target.toNat
    | throw (IO.userError "expected a float source")
  return s!"{result.target} {result.flags} {(result.word.map toString).getD "NaN"}"

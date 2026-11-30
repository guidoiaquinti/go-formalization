import GoLean.Math.Big.IntExponent
import GoDiff.Math.Bits.Tuple

open GoLean.Math.Big.IntExponent

def main : IO Unit := runTuple fun row => do
  let [receiver, hasX, x, hasY, y, hasM, m] := row
    | throw (IO.userError "expected receiver and signed power operands")
  let optional (present value : Int) := if present == 0 then none else some value
  let receiver := receiver != 0
  let x := optional hasX x
  let y := optional hasY y
  let m := optional hasM m
  let result := publicExp receiver x y m
  unless exp receiver x y m false == result && exp receiver x y m true == result &&
      expSlow receiver x y m == result do
    throw (IO.userError "signed exponent model entry points disagree")
  return match result with
  | .value n => toString n
  | .noInverse => "no inverse"
  | .nilPointer => "nil pointer"

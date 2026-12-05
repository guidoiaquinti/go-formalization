import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.SubsterTypOrNil

open GoLean.Go.Types.SubsterTypOrNil

def main : IO Unit := runTuple fun row => do
  let [invalid, input, result] := row |
    throw (IO.userError "expected invalid, input and delegated result")
  let descriptor := if input < 0 then none else some input.toNat
  let result := typOrNil invalid.toNat descriptor fun value =>
    if input.toNat != value then .error "wrong descriptor"
    else if result < 0 then .error "runtime panic"
    else .ok result.toNat
  return match result with
  | .ok identity => toString identity
  | .error msg => msg

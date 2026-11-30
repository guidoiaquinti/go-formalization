import GoLean.Go.Types.GenericState
import GoDiff.Math.Bits.Tuple

open GoLean.Go.Types.GenericState

def main : IO Unit := runTuple fun row => do
  let [mode, x, y, z] := row | throw (IO.userError "invalid generic state fixture")
  if mode == 0 then
    let alias := if x == 0 || x == 6 then none else some ⟨x == 2 || x == 4 || x == 5, x == 3 || x == 4⟩
    let named := if y < 2 || y == 5 then none else some ⟨y != 2, y == 4, z.toNat⟩
    return toString (isGeneric alias named)
  let bound := match y with
    | 0 => BoundView.absent
    | 1 | 2 | 3 => .other
    | 4 => .interface none
    | 5 => .interface (some ⟨some [], false, 0⟩)
    | 6 => .interface (some ⟨none, false, 0⟩)
    | _ => .interface (some ⟨some [⟨1, 1, 1, 1, false⟩], false, 0⟩)
  return toString (hasEmptyTypeset (if x < 2 then none else some bound))

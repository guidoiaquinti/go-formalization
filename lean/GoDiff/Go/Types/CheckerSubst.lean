import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.CheckerSubst

open GoLean.Go.Types.CheckerSubst
open GoLean.Go.Types.SubstMap (Map Argument)

private def decode : List Int → IO Map
  | [] => pure []
  | id :: replacement :: rest => do
    let argument := if replacement < 0 then Argument.absent else .value replacement.toNat
    return (id.toNat, argument) :: (← decode rest)
  | _ => throw (IO.userError "incomplete substitution map")

def main : IO Unit := runTuple fun row => do
  let expanding :: context :: kind :: id :: outcome :: raw := row |
    throw (IO.userError "incomplete substitution row")
  let identity := if id < 0 then none else some id.toNat
  let input := if kind == 1 then Input.basic id.toNat
    else if kind == 2 then .param id.toNat else .other identity
  let mapping ← decode raw
  let result := subst (expanding == 1) (context == 1) input mapping fun actual _ =>
    if actual != identity then .error "wrong delegate input"
    else if outcome < 0 then .error "nil typ" else .ok (some outcome.toNat)
  return match result with
  | .error msg => msg
  | .ok none => "nil"
  | .ok (some value) => toString value

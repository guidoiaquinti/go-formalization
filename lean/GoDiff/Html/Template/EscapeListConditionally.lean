import GoDiff.Math.Bits.Tuple
import GoLean.Html.Template.EscapeListConditionally

open GoLean.Html.Template

def main : IO Unit := runTuple fun row => do
  let [mode, jumps] := row | throw (IO.userError "expected filter and jump count")
  let prepare (state : Nat × Bool) := state.2
  let traverse (state : Nat × Bool) (trial : Bool) (start : Nat) :=
    ((state.1 + jumps.toNat, state.2), trial, if jumps == 0 then start else 30)
  let filter := if mode == 0 then none else some fun shared _ _ => (shared, true, mode == 2)
  let merge (state : Nat × Bool) (trial : Bool) := (state.1, trial)
  let (state, result, accepted) :=
    escapeListConditionally prepare traverse filter merge id (0, false) 0
  return s!"{result} {accepted} {state.1} {state.2}"

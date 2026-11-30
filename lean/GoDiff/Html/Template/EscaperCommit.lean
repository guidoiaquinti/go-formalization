import GoDiff.Math.Bits.Tuple
import GoLean.Html.Template.EscaperCommit

open GoLean.Html.Template

def main : IO Unit := runTuple fun row => do
  let [ns, funcs, derived, edits] := row | throw (IO.userError "expected commit fixture")
  let apply (state : Bool × Bool × Bool × Bool) (stage : CommitStage) :
      (Bool × Bool × Bool × Bool) × Except String Unit :=
    match stage with
    | .functions => ((funcs != 0, state.2), .ok ())
    | .derived =>
      if ns == 0 then (state, .error "no templates")
      else ((state.1, derived != 0, state.2.2.1, state.2.2.2), .ok ())
    | .actions | .templates | .text =>
      ((state.1, state.2.1, edits != 0, state.2.2.2), .ok ())
    | .reset => ((state.1, state.2.1, state.2.2.1, true), .ok ())
  let ((f, d, e, reset), result) := escaperCommit apply (false, false, false, false)
  let status := match result with
    | .ok () => "ok"
    | .error err => err
  return s!"{status} {f} {d} {e} {reset}"

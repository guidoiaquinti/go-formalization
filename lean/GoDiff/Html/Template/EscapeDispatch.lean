import GoDiff.Math.Bits.Tuple
import GoLean.Html.Template.EscapeDispatch

open GoLean.Html.Template

def main : IO Unit := runTuple fun row => do
  let [fixture] := row | throw (IO.userError "expected dispatch fixture")
  let node := (#[.action, .breakNode, .comment, .continueNode, .ifNode, .list, .range,
    .template, .text, .withNode] : Array EscapeNode)[fixture.toNat]?.getD .unsupported
  let delegate (kind : EscapeNode) (_ : String) (_ : Nat) : String × Nat :=
    match kind with
    | .action => ("action", 0)
    | .ifNode => ("if", 27)
    | .withNode => ("with", 27)
    | .range => ("range", 0)
    | .template => ("template", 10)
    | .list | .text => ("plain", 10)
    | _ => ("wrong", 99)
  match escaperEscape delegate (fun isBreak _ _ => if isBreak then "break" else "continue")
    30 node "none" 0 with
  | .error () => return "panic"
  | .ok (effect, state) => return s!"{state} {effect}"

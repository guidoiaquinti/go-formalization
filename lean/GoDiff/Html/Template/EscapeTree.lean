import GoDiff.Math.Bits.Tuple
import GoLean.Html.Template.EscapeTree

open GoLean.Html.Template

def main : IO Unit := runTuple fun row => do
  let [state, mode] := row | throw (IO.userError "expected context state and fixture")
  let name := "callee"
  let derivedName := if state == 0 then name else "callee$htmltemplate_stateJS"
  let cached := if mode == 0 then some (27 : Int) else none
  let lookup (key : String) : Option Int :=
    if mode < 3 then none
    else if key == name then some 1
    else if mode == 4 then some 2 else none
  let (key, cloned, result) := escapeTree name derivedName cached (mode == 2) lookup
    (fun _ _ => 3) (fun tree => if tree == 2 then 12 else state)
  let resultText := match result with
    | .ok out => toString out
    | .error .missing => "missing"
    | .error .incomplete => "incomplete"
  return s!"{key} {cloned.isSome} {resultText}"

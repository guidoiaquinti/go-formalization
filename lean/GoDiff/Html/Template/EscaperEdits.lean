import GoDiff.Math.Bits.Tuple
import GoLean.Html.Template.EscaperEdits

open GoLean.Html.Template

def main : IO Unit := runTuple fun row => do
  let [slot, value] := row | throw (IO.userError "expected map slot and edit")
  let slot : Option (Option Int) := if slot == 0 then some none
    else if slot == 1 then some (some 0) else none
  let report := fun result : Except EditError Int =>
    match result with
    | .ok value => toString value
    | .error .shared => "shared"
    | .error .nilMap => "nil-map"
  return String.intercalate " " [
    report (editActionNode slot value), report (editTemplateNode slot value),
    report (editTextNode slot value)]

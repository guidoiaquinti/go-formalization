import GoDiff.Math.Bits.Tuple
import GoLean.Html.Template.EscapeTemplate

open GoLean.Html.Template

def main : IO Unit := runTuple fun row => do
  let [changed, output, kind] := row | throw (IO.userError "expected name change, state, and map slot")
  let resolved := if changed == 0 then "callee" else "callee$htmltemplate_stateJS"
  let slot := if kind == 0 then none else some (if kind == 1 then none else some "old")
  match escapeTemplate "callee" resolved output slot with
  | .error .shared => return "shared"
  | .error .nilMap => return "nil-map"
  | .ok (state, edit) => return s!"{state} {(edit.getD none).getD "-"}"

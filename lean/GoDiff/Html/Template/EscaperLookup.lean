import GoDiff.Math.Bits.Tuple
import GoLean.Html.Template.EscaperLookup

open GoLean.Html.Template

private def report (result : Except LookupError String) : String :=
  match result with
  | .ok value => value
  | .error .nilNamespace => "nil-namespace"
  | .error .emptyNamespace => "empty-namespace"

def main : IO Unit := runTuple fun row => do
  let [space, direct, derived] := row | throw (IO.userError "expected namespace and two lookup flags")
  let entries : Option (List Nat) :=
    if space == 0 then none else if space == 1 then some []
    else if space == 2 then some [0] else some [1, 0]
  let lookup := fun _ : Nat => if direct == 1 then some "text" else none
  let fallback := if derived == 1 then some "derived" else none
  let member := report ((arbitraryTemplate entries).map toString)
  let found := report ((escaperTemplate entries lookup fallback).map (·.getD "missing"))
  return member ++ " " ++ found

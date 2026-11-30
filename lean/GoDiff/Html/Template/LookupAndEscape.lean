import GoDiff.Math.Bits.Tuple
import GoLean.Html.Template.LookupAndEscape

open GoLean.Html.Template

def main : IO Unit := runTuple fun row => do
  let [fixture] := row | throw (IO.userError "expected fixture")
  let target := if fixture == 0 then none else some "target"
  let cached : Option (Except String Unit) :=
    if fixture == 3 then some (.error "cached") else if fixture == 6 then some (.ok ()) else none
  let (guarded, selected, result) := lookupAndEscapeTemplate target cached
    (fixture != 1 && fixture != 3) (fixture != 2)
    (fun _ => if fixture == 5 || fixture == 6 then .error "fresh" else .ok ())
  let status := match result with
    | .ok () => "ok"
    | .error .undefined => "undefined"
    | .error .incomplete => "incomplete"
    | .error .outOfSync => "out-of-sync"
    | .error (.escaping err) => err
  return s!"{guarded} {selected.getD "-"} {status}"

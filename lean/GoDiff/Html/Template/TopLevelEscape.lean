import GoDiff.Math.Bits.Tuple
import GoLean.Html.Template.TopLevelEscape

open GoLean.Html.Template

def main : IO Unit := runTuple fun row => do
  let [fixture] := row | throw (IO.userError "expected escape fixture")
  let name := if fixture == 3 then "missing" else "root"
  let diagnostic := if fixture == 2 then some "prior" else if fixture == 3 then some "missing" else none
  let disable (s : String × Bool) (n : String) (_ : String) :=
    if n == "root" then ("disabled", s.2) else s
  let (state, result) := topLevelEscapeTemplate diagnostic (fixture == 0 || fixture == 2)
    name (fun err n => err ++ " " ++ n) (fun n => "end " ++ n) disable
    (fun s => (s.1, true)) (fun s _ => ("enabled", s.2)) ("initial", false)
  let status := match result with
    | .ok () => "ok"
    | .error err => err
  return s!"{status}|{state.1}|{state.2}"

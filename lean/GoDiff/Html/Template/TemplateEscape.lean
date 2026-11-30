import GoDiff.Math.Bits.Tuple
import GoLean.Html.Template.TemplateEscape

open GoLean.Html.Template

def main : IO Unit := runTuple fun row => do
  let [fixture] := row | throw (IO.userError "expected template fixture")
  let cache : Option (Except String Unit) :=
    if fixture == 3 then some (.error "cached") else if fixture == 4 then some (.ok ()) else none
  let escape (_ : Unit) : Except String Unit :=
    if fixture == 1 then .ok () else .error "fresh"
  let (guarded, saved, result) :=
    templateEscape cache (fixture == 1 || fixture == 2) "incomplete" escape
  let render : Except String Unit → String
    | .ok () => "ok"
    | .error err => err
  return s!"{guarded} {render result} {(saved.map render).getD "-"}"

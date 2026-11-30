import GoDiff.Math.Bits.Tuple
import GoLean.Html.Template.TemplateExecute

open GoLean.Html.Template

def main : IO Unit := runTuple fun row => do
  let [named, fixture, capacity] := row | throw (IO.userError "expected template and writer fixtures")
  let escape (_ : Bool) : Bool × Except String Unit :=
    (true, if fixture < 2 then .ok () else .error "escape")
  let execute (state : Bool) (writer : String) (data : String) :
      Bool × String × Except String Unit :=
    let full := if fixture == 0 then "A" ++ data else "AB"
    let written := String.ofList (full.toList.take capacity.toNat)
    (state, writer ++ written, if capacity.toNat < full.length then .error "write"
      else if fixture == 1 then .error "runtime" else .ok ())
  let (escaped, written, result) :=
    if named == 0 then templateExecute escape execute false "" "&lt;"
    else templateExecuteTemplate
      (fun _ name => (true, if name == "target" && fixture < 2 then .ok name
        else .error (if fixture == 3 then "missing" else "escape")))
      (fun state target writer data =>
        if target == "target" then execute state writer data else (state, writer, .error "wrong target"))
      false "" (if fixture == 3 then "missing" else "target") "&lt;"
  let status := match result with
    | .ok () => "ok"
    | .error err => err
  return s!"{status}|{written}|{escaped}"

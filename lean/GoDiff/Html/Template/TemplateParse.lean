import GoDiff.Math.Bits.Tuple
import GoLean.Html.Template.TemplateParse

open GoLean.Html.Template

def main : IO Unit := runTuple fun row => do
  let [executed, fixture] := row | throw (IO.userError "expected receiver state and source fixture")
  let checked : Except String Unit := if executed == 1 then .error "executed" else .ok ()
  let parse : String → Except String (List (String × String))
    | "0" => .ok [("root", "R"), ("child", "C")]
    | "1" => .ok [("root", "B"), ("child", "C")]
    | "2" => .ok [("root", "R"), ("child", "D")]
    | "3" => .ok [("root", "R"), ("child", "C"), ("extra", "E")]
    | "4" => .ok [("root", "B"), ("child", "D"), ("extra", "E")]
    | _ => .error "syntax"
  let publish (state : String → String) (name tree : String) :=
    fun key => if key == name then tree else state key
  let initial (name : String) := if name == "root" then "R" else if name == "child" then "C" else "-"
  let (state, result) := templateParse checked parse publish initial (toString fixture)
  let status := match result with
    | .ok () => "ok"
    | .error err => err
  return s!"{status} {state "root"} {state "child"} {state "extra"}"

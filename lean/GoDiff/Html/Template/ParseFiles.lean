import GoDiff.Math.Bits.Tuple
import GoLean.Html.Template.ParseFiles

open GoLean.Html.Template

def main : IO Unit := runTuple fun row => do
  let entry :: receiver :: files := row | throw (IO.userError "expected entry point, receiver and files")
  let check (_ : Option String) : Except String Unit :=
    if receiver == 2 then .error "executed" else .ok ()
  let readFile : String → Except String (String × String)
    | "0" => .ok ("a", "A")
    | "1" => .ok ("a", "B")
    | "2" => .ok ("x", "{{")
    | "4" => .ok ("b", "B")
    | _ => .error "read"
  let parse (result : String) (_ name text : String) : String × Except String Unit :=
    if text == "{{" then (result, .error "parse") else (result ++ name ++ text, .ok ())
  let root := if receiver == 0 then none else some "a"
  let files := files.map toString
  let (writes, result) :=
    if entry == 0 then parseFiles check "empty" readFile parse root "" files
    else if entry == 1 then templateParseFiles check "empty" readFile parse root "" files
    else packageParseFiles check "empty" readFile parse "" files
  let answer := match result with
    | .ok name => "ok " ++ name.getD "-"
    | .error err => err
  return s!"{answer}|{writes}"

import GoDiff.Math.Bits.Tuple
import GoLean.Html.Template.ParseFS

open GoLean.Html.Template

def main : IO Unit := runTuple fun row => do
  let entry :: receiver :: patterns := row | throw (IO.userError "expected entry point, receiver and patterns")
  let glob : String → Except String (List String)
    | "0" => .ok ["a", "b"]
    | "1" => .ok ["b"]
    | "2" => .ok []
    | _ => .error "glob"
  let parse (root : Int) (names : List String) : Except String String :=
    if root == 2 then .error "executed"
    else if names.isEmpty then .error "empty"
    else .ok (String.intercalate "" names)
  let patterns := patterns.map toString
  let noMatches (p : String) := "no-match " ++ p
  let globOn (fs : Bool) (p : String) :=
    if fs then glob p else .error "wrong filesystem"
  let parseOn (root : Int) (fs : Bool) (names : List String) :=
    if fs then parse root names else .error "wrong filesystem"
  let result := if entry == 0 then parseFS glob noMatches (parse receiver) patterns
    else if entry == 1 then templateParseFS receiver true globOn noMatches parseOn patterns
    else packageParseFS true globOn noMatches
      (fun (root : Option Int) fs names =>
        if root.isNone then parseOn 0 fs names else .error "wrong receiver") patterns
  match result with
  | .error err => return err
  | .ok names => return names

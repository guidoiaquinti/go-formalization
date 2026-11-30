import GoDiff.Math.Bits.Tuple
import GoLean.Html.Template.AddParseTree

open GoLean.Html.Template

def main : IO Unit := runTuple fun row => do
  let [executed, target, empty] := row | throw (IO.userError "expected add-tree fixture")
  let name := if target == 0 then "root" else if target == 1 then "child" else "new"
  let checked : Except String Unit := if executed == 1 then .error "executed" else .ok ()
  let text (n : String) (tree : String) : Except String (String × String) :=
    .ok (n, if n == "root" && tree == "empty" then "old" else tree)
  let (published, result) := addParseTree checked text
    (fun _ n pair => n ++ " " ++ pair.2) "-" name (if empty == 1 then "empty" else "new")
  match result with
  | .error err => return s!"{err} {published}"
  | .ok (n, tree) => return s!"{n} {tree} {published}"

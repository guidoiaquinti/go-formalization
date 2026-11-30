import GoDiff.Math.Bits.Tuple
import GoLean.Html.Template.TemplateClone

open GoLean.Html.Template

def main : IO Unit := runTuple fun row => do
  let [receiver, executed] := row | throw (IO.userError "expected receiver and execution mode")
  let root := if receiver == 0 then "root" else "child"
  let execution := if executed == 1 then "root" else if executed == 2 then "child" else ""
  match templateClone root (root == execution) (fun name => "blocked " ++ name)
    (fun _ => .ok [("root", "R"), ("child", "C")])
    (fun name => name != execution) (fun tree => tree ++ "'") with
  | .error err => return err
  | .ok (name, trees) =>
    return s!"{name} {String.intercalate " " (trees.map fun (key, tree) => key ++ "=" ++ tree)}"

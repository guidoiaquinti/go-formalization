import GoDiff.Math.Bits.Tuple
import GoLean.Text.Template.Parse.BoolNode

open GoLean.Text.Template.Parse

def main : IO Unit := runTuple fun row => do
  let present :: value :: nodeType :: pos :: tree :: builderPresent :: bytes := row
    | throw (IO.userError "expected Boolean node input")
  let treeId := if tree == -1 then none else some tree
  let node := if present == 0 then none else some ⟨nodeType, pos, treeId, value != 0⟩
  let builder := if builderPresent == 0 then none else some (bytes.map Int.toNat)
  let stringResult := (boolNodeString node).getD "panic"
  let writeResult := (boolNodeWriteTo node builder).elim "panic"
    (fun output => String.intercalate "," (output.map toString))
  let treeResult := (boolNodeTree node).elim "panic" (fun id => toString (id.getD (-1)))
  let copyResult := (boolNodeCopy node).elim "panic" fun (fields, fresh) =>
    s!"{fields.nodeType},{fields.pos},{fields.tree.getD (-1)},{fields.value},{fresh}"
  return String.intercalate "|" [stringResult, writeResult, treeResult, copyResult]

import GoDiff.Math.Bits.Tuple
import GoLean.Text.Template.Parse.LiteralNodes

open GoLean.Text.Template.Parse

private def render (nodeType : Int) (text : String) (written : Option (List Nat))
    (tree : Option (Option Int)) (copied : Option (LiteralNodeFields × Bool)) : String :=
  let writtenText := written.elim "panic" (fun output => String.intercalate "," (output.map toString))
  let treeText := tree.elim "panic" (fun id => toString (id.getD (-1)))
  let copyText := copied.elim "panic" fun (fields, fresh) =>
    s!"{fields.nodeType},{fields.pos},{fields.tree.getD (-1)},{fresh}"
  String.intercalate "|" [toString nodeType, text, writtenText, treeText, copyText]

def main : IO Unit := runTuple fun row => do
  let present :: nodeType :: pos :: tree :: builderPresent :: bytes := row
    | throw (IO.userError "expected literal node input")
  let treeId := if tree == -1 then none else some tree
  let node := if present == 0 then none else some ⟨nodeType, pos, treeId⟩
  let builder := if builderPresent == 0 then none else some (bytes.map Int.toNat)
  let dot := render (dotNodeType node) (dotNodeString node) (dotNodeWriteTo node builder)
    (dotNodeTree node) (dotNodeCopy node)
  let nilResult := render (nilNodeType node) (nilNodeString node) (nilNodeWriteTo node builder)
    (nilNodeTree node) (nilNodeCopy node)
  return dot ++ "|" ++ nilResult

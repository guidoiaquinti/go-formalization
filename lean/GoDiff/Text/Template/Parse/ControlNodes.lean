import GoDiff.Math.Bits.Tuple
import GoLean.Text.Template.Parse.ControlNodes

open GoLean.Text.Template.Parse

private def showBytes (output : Option (List UInt8)) : String :=
  output.elim "panic" fun data => String.intercalate "," ("0" :: data.map (fun b => toString b.toNat))

private def render (text written : Option (List UInt8)) (tree : Option (Option Int))
    (copied : Option (ControlNodeFields × Bool)) : String :=
  let treeText := tree.elim "panic" fun id => toString (id.getD (-1))
  let copyText := copied.elim "panic" fun (fields, fresh) =>
    s!"{fields.nodeType},{fields.pos},{fields.line},{(fields.tree.map ControlNodeTree.identity).getD (-1)},{fresh}"
  String.intercalate "|" [showBytes text, showBytes written, treeText, copyText]

def main : IO Unit := runTuple fun row => do
  let present :: tag :: pos :: line :: identity :: liveBuilder :: leftLen :: rightLen :: raw := row
    | throw (IO.userError "expected control node profile")
  let leftLength := leftLen.toNat
  let rightLength := rightLen.toNat
  if leftLength + rightLength > raw.length then
    throw (IO.userError "invalid delimiter lengths")
  let bytes ← raw.mapM fun value => return (← wordInput 8 value).toNat.toUInt8
  let tree := if identity == -1 then none
    else some ⟨identity, bytes.take leftLength, (bytes.drop leftLength).take rightLength⟩
  let node := if present == 0 then none else some ⟨tag, pos, line, tree⟩
  let builder := if liveBuilder == 0 then none else some (bytes.drop (leftLength + rightLength))
  let breakRow := render (breakNodeString node) (breakNodeWriteTo node builder)
    (breakNodeTree node) (breakNodeCopy node)
  let continueRow := render (continueNodeString node) (continueNodeWriteTo node builder)
    (continueNodeTree node) (continueNodeCopy node)
  return breakRow ++ "|" ++ continueRow

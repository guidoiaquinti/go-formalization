import GoDiff.Math.Bits.Tuple
import GoLean.Text.Template.Parse.ElseNode

open GoLean.Text.Template.Parse

private def byteWire (bytes : List Nat) : String :=
  String.intercalate "," (bytes.map toString)

def main : IO Unit := runTuple fun row => do
  let present :: hasBuilder :: kind :: pos :: line :: tree :: initialSize :: leftSize :: tail := row
    | throw (IO.userError "expected else node properties")
  let initial := (tail.take initialSize.toNat).map Int.toNat
  let rest := tail.drop initialSize.toNat
  let left := (rest.take leftSize.toNat).map Int.toNat
  let right := (rest.drop leftSize.toNat).map Int.toNat
  let node := if present == 0 then none
    else some ⟨kind, pos, line, if tree == 0 then none else some ⟨tree.toNat, left, right⟩, 0⟩
  let (ok, final) := elseNodeWriteTo node (if hasBuilder == 0 then none else some initial)
  let written := (if ok then "ok:" else "panic:") ++ final.elim "nil" byteWire
  let rendered := (elseNodeString node).elim "panic" byteWire
  let treeResult := (elseNodeTree node).elim "panic" (fun result => toString (result.map ElseNodeTree.identity |>.getD 0))
  let copied := (elseNodeCopy node).elim "panic" fun result =>
    s!"{result.nodeType},{result.pos},{result.line},{result.tree.map ElseNodeTree.identity |>.getD 0},{result.identity != 0}"
  return String.intercalate "~" [written, rendered, treeResult, copied, toString (elseNodeType node)]

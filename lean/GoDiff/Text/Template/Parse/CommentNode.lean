import GoDiff.Math.Bits.Tuple
import GoLean.Text.Template.Parse.CommentNode

open GoLean.Text.Template.Parse

private def byteWire (bytes : List Nat) : String :=
  String.intercalate "," (bytes.map toString)

def main : IO Unit := runTuple fun row => do
  let present :: hasTree :: hasBuilder :: nodeType :: pos :: initialSize :: leftSize :: rightSize :: raw := row
    | throw (IO.userError "expected comment profile")
  let bytes := raw.map Int.toNat
  let initial := bytes.take initialSize.toNat
  let afterInitial := bytes.drop initialSize.toNat
  let left := afterInitial.take leftSize.toNat
  let afterLeft := afterInitial.drop leftSize.toNat
  let right := afterLeft.take rightSize.toNat
  let body := afterLeft.drop rightSize.toNat
  let tree := if hasTree == 0 then none else some ⟨1, left, right⟩
  let node := if present == 0 then none else some ⟨0, nodeType, pos, tree, body⟩
  let (ok, final) := commentNodeWriteTo node (if hasBuilder == 0 then none else some initial)
  let written := (if ok then "ok:" else "panic:") ++ final.elim "nil" byteWire
  let rendered := (commentNodeString node).elim "panic" byteWire
  let treeResult := (commentNodeTree node).elim "panic" (fun found => toString (found.map CommentTree.identity |>.getD 0))
  let copied := (commentNodeCopy node).elim "panic" fun comment =>
    s!"{comment.nodeType},{comment.pos},{comment.tree.map CommentTree.identity |>.getD 0},{comment.identity != 0}:{byteWire comment.text}"
  return String.intercalate "~" [written, rendered, treeResult, copied]

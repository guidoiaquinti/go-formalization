import GoDiff.Math.Bits.Tuple
import GoLean.Text.Template.Parse.EndNode

open GoLean.Text.Template.Parse

private def byteWire (bytes : List Nat) : String :=
  String.intercalate "," (bytes.map toString)

def main : IO Unit := runTuple fun row => do
  let present :: hasBuilder :: kind :: pos :: tree :: initialSize :: leftSize :: tail := row
    | throw (IO.userError "expected end node properties")
  let initial := (tail.take initialSize.toNat).map Int.toNat
  let rest := tail.drop initialSize.toNat
  let left := (rest.take leftSize.toNat).map Int.toNat
  let right := (rest.drop leftSize.toNat).map Int.toNat
  let node := if present == 0 then none
    else some ⟨kind, pos, if tree == 0 then none else some ⟨tree.toNat, left, right⟩, 0⟩
  let (ok, final) := endNodeWriteTo node (if hasBuilder == 0 then none else some initial)
  let written := (if ok then "ok:" else "panic:") ++ final.elim "nil" byteWire
  let rendered := (endNodeString node).elim "panic" byteWire
  let treeResult := (endNodeTree node).elim "panic" (fun result => toString (result.map EndNodeTree.identity |>.getD 0))
  let copied := (endNodeCopy node).elim "panic" fun result =>
    s!"{result.nodeType},{result.pos},{result.tree.map EndNodeTree.identity |>.getD 0},{result.identity != 0}"
  return String.intercalate "~" [written, rendered, treeResult, copied]

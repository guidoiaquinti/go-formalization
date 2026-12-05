import GoDiff.Math.Bits.Tuple
import GoLean.Text.Template.Parse.BranchNode

open GoLean.Text.Template.Parse

private def byteWire (bytes : List Nat) : String :=
  String.intercalate "," (bytes.map toString)

def main : IO Unit := runTuple fun row => do
  let present :: hasBuilder :: kind :: pos :: line :: tree :: pipe :: body :: elseBody ::
      initialSize :: leftSize :: rightSize :: tail := row
    | throw (IO.userError "expected branch properties")
  let initial := (tail.take initialSize.toNat).map Int.toNat
  let delimiters := (tail.drop initialSize.toNat).map Int.toNat
  let left := delimiters.take leftSize.toNat
  let right := (delimiters.drop leftSize.toNat).take rightSize.toNat
  let child := fun tag : Int => if tag == 0 then none else some tag.toNat
  let node := if present == 0 then none
    else some ⟨kind, pos, line, if tree == 0 then none else some ⟨tree.toNat, left, right⟩,
      child pipe, child body, child elseBody, 0⟩
  let writer : BranchWriteChild := fun id buffer =>
    match id with
    | none => (false, buffer)
    | some tag =>
      if tag == 1 then (true, buffer)
      else match buffer with
        | none => (false, none)
        | some out => (tag != 3, some (out ++ [tag + 64, 255]))
  let (ok, final) := branchNodeWriteTo node (if hasBuilder == 0 then none else some initial) writer writer
  let written := (if ok then "ok:" else "panic:") ++ final.elim "nil" byteWire
  let rendered := (branchNodeString node writer writer).elim "panic" byteWire
  let treeResult := (branchNodeTree node).elim "panic" (fun result => toString (result.map BranchTree.identity |>.getD 0))
  let copied := (branchNodeCopy node).elim "panic" fun result =>
    match result with
    | .node kind copy =>
      s!"{branchKindTag kind},{copy.nodeType},{copy.pos},{copy.line},{copy.tree.map BranchTree.identity |>.getD 0},{copy.pipe.getD 0},{copy.body.getD 0},{copy.elseBody.getD 0},{copy.identity != 0}"
  return String.intercalate "~" [written, rendered, treeResult, copied]

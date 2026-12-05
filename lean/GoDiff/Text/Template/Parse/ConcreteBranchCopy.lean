import GoDiff.Math.Bits.Tuple
import GoLean.Text.Template.Parse.ConcreteBranchCopy

open GoLean.Text.Template.Parse

private def resultWire (result : ConcreteBranchResult) : String :=
  let copy := result.1.elim "panic" fun result =>
    match result with
    | .node kind copy =>
      s!"{branchKindTag kind},{copy.nodeType},{copy.pos},{copy.line},{copy.tree.map BranchTree.identity |>.getD 0},{copy.pipe.getD 0},{copy.body.getD 0},{copy.elseBody.getD 0},{copy.identity != 0}"
  copy ++ ":" ++ String.intercalate "," (result.2.map toString)

def main : IO Unit := runTuple fun row => do
  let [present, tag, pos, line, tree, pipe, body, elseBody] := row
    | throw (IO.userError "expected concrete branch copy properties")
  let child := fun tag : Int => if tag == 0 then none else some tag.toNat
  let node := if present == 0 then none
    else some ⟨tag, pos, line, if tree == 0 then none else some ⟨tree.toNat, [], []⟩,
      child pipe, child body, child elseBody, 0⟩
  let copyChild : Nat → BranchChildCopy := fun stage id =>
    match id with
    | none => (.ok none, [])
    | some tag =>
      if tag == 1 then (.ok (some 9), [])
      else if tag == 2 then (.ok (some 10), [stage])
      else (.error (), [stage])
  let copy (run : Option BranchFields → BranchChildCopy → BranchChildCopy → BranchChildCopy →
      ConcreteBranchResult) := resultWire (run node (copyChild 1) (copyChild 2) (copyChild 3))
  return String.intercalate "~" [copy ifNodeCopy, copy rangeNodeCopy, copy withNodeCopy]

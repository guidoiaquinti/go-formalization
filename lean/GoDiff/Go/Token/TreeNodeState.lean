import GoDiff.Math.Bits.Tuple
import GoLean.Go.Token.TreeNodeState

open GoLean.Go.Token

def main : IO Unit := runTuple fun row => do
  let [hasLeft, left, hasRight, right, child] := row | throw (IO.userError "expected AVL node fixture")
  let l := if hasLeft == 1 then some left else none
  let r := if hasRight == 1 then some right else none
  let candidate := if child == 0 then none else some 4
  let links : NodeLinks :=
    ⟨l.map (fun _ => 2), r.map (fun _ => 3), candidate.map (fun _ => 9)⟩
  let updatedLeft := nodeSetLeft links 1 candidate
  let updatedRight := nodeSetRight links 1 candidate
  let (height, balance) := nodeUpdate l r
  let render (view : NodeLinks) :=
    s!"{view.left.getD 0} {view.right.getD 0} {view.childParent.getD 0}"
  return s!"{nodeSafeHeight l} {nodeSafeHeight r} {height} {balance} {render updatedLeft} {render updatedRight}"

import GoDiff.Math.Bits.Tuple
import GoLean.Go.Token.TreeInsertion

open GoLean.Go.Token

private def position (tree : RotationTree) (id : Nat) : Nat → Nat → Nat → Bool → Nat × Nat × Bool
  | 0, current, parent, left => (current, parent, left)
  | fuel + 1, current, parent, left =>
    if current = 0 || current = id then (current, parent, left)
    else
      let node := tree.node current
      if id < current then position tree id fuel node.left current true
      else position tree id fuel node.right current false

private def wire (outcome : String) (tree : RotationTree) : String :=
  let ids := [1, 2, 3].filter fun id => (tree.node id).height ≥ 0
  let nodes := ids.map fun id =>
    let n := tree.node id
    s!"{id}:{n.left},{n.right},{n.parent},{n.height},{n.balance}"
  s!"{outcome} {tree.root} [{String.intercalate ";" nodes}]"

def main : IO Unit := runTuple fun row => do
  let [op, a, b, c] := row | throw (IO.userError "expected operation and three file IDs")
  let mut tree : RotationTree := ⟨0, Array.replicate 4 {height := -1}⟩
  let mut outcome := "ok"
  for id in ([a,b,c].map Int.toNat) do
    if id != 0 && outcome == "ok" then
      let file := if id == 4 then 2 else id
      let (current, parent, left) := position tree file tree.nodes.size tree.root 0 false
      let result := if op == 0 then treeAdd tree id current parent left
        else treeSet tree id current parent left
      match result with
      | .ok next => tree := next
      | .error problem => outcome := problem
  return wire outcome tree

import GoDiff.Math.Bits.Tuple
import GoLean.Go.Token.TreeDeletion

open GoLean.Go.Token

private def decode : List Int → Array RotationNode → IO (Array RotationNode)
  | [], nodes => pure nodes
  | left :: right :: parent :: height :: balance :: rest, nodes =>
    decode rest (nodes.push ⟨left.toNat, right.toNat, parent.toNat, height, balance⟩)
  | _, _ => throw (IO.userError "incomplete node")

def main : IO Unit := runTuple fun row => do
  let op :: id :: root :: rest := row | throw (IO.userError "expected operation, node, root")
  let nodes ← decode rest #[{}]
  let t : RotationTree := ⟨root.toNat, nodes⟩
  let result := if op = 0 then (treeDelete t id.toNat).map (fun next => (0, next))
    else if op = 1 then treeDeleteMin t id.toNat nodes.size
    else (treeDeleteSwap t id.toNat).map (fun next => (0, next))
  match result with
  | .error problem => return problem
  | .ok (removed, next) =>
    let records := (List.range (nodes.size - 1)).map fun index =>
      let n := next.node (index + 1)
      s!"{n.left},{n.right},{n.parent},{n.height},{n.balance}"
    return s!"{removed} {next.root} {String.intercalate ";" records}"

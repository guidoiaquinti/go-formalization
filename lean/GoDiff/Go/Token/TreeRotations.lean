import GoDiff.Math.Bits.Tuple
import GoLean.Go.Token.TreeRotations

open GoLean.Go.Token

private def leaf (parent : Nat) : RotationNode := {parent := parent}

private def fixture (side mask : Nat) (left : Bool) : RotationTree :=
  let a := if mask % 2 == 1 then 3 else 0
  let b := if mask / 2 % 2 == 1 then 4 else 0
  let c := if mask / 4 == 1 then 5 else 0
  let parent := if side == 0 then 0 else 6
  let n1 : RotationNode := if left then ⟨a, 2, parent, 0, 0⟩ else ⟨2, c, parent, 0, 0⟩
  let n2 : RotationNode := if left then ⟨b, c, 1, 0, 0⟩ else ⟨a, b, 1, 0, 0⟩
  let n6 : RotationNode := if side == 1 then ⟨1, 0, 0, 0, 0⟩ else if side == 2 then ⟨0, 1, 0, 0, 0⟩ else {}
  ⟨if side == 0 then 1 else 6, #[{}, n1, n2,
    leaf (if left then 1 else 2), leaf 2, leaf (if left then 2 else 1), n6, leaf 6]⟩

private def wire (id : Nat) (tree : RotationTree) : String :=
  let n := tree.node 1
  let p := tree.node 2
  let outer := tree.node 6
  s!"{id} {tree.root} {outer.left} {outer.right} {n.parent} {n.left} {n.right} {n.height} {n.balance} {p.parent} {p.left} {p.right} {p.height} {p.balance} {(tree.node 4).parent}"

def main : IO Unit := runTuple fun row => do
  let [op, side, mask, variant] := row | throw (IO.userError "expected rotation fixture")
  let tree := fixture side.toNat mask.toNat (op != 3)
  let parent := if side == 0 then 0 else 6
  let fresh := if variant == 1 then 0 else 7
  match op with
  | 0 =>
    let result := treeSetRoot tree fresh
    return s!"{result.root} {(result.node fresh).parent}"
  | 1 =>
    match treeReplaceChild tree parent (if variant == 2 then 7 else 1) fresh with
    | .error msg => return msg
    | .ok result =>
      return s!"{result.root} {(result.node 6).left} {(result.node 6).right} {(result.node fresh).parent}"
  | _ =>
    let output := if op == 2 then treeRotateLeft tree 1 else treeRotateRight tree 1
    match output with
    | .error msg => return msg
    | .ok (id, result) => return wire id result

import GoLean.Go.Token.TreeInsertion

namespace GoLean.Go.Token

/-- The selected link initially holds a nonzero node in a finite valid tree. -/
def treeDeleteMin (t : RotationTree) (id : Nat) : Nat → Except String (Nat × RotationTree)
  | 0 => .error "left descent exceeded tree size"
  | fuel + 1 => do
    let x := t.node id
    if x.left = 0 then
      return (id, ← treeReplaceChild t x.parent id x.right)
    treeDeleteMin t x.left fuel

/-- The selected node has two children. Node IDs preserve object identity. -/
def treeDeleteSwap (t : RotationTree) (id : Nat) : Except String RotationTree := do
  let x := t.node id
  let (successor, pruned) ← treeDeleteMin t x.right t.nodes.size
  let oldParent := (pruned.node successor).parent
  let start := if oldParent = id then successor else oldParent
  let replaced ← treeReplaceChild pruned x.parent id successor
  let right := (pruned.node id).right
  let linked := ((replaced.modify successor fun _ => {x with right := right}).modify
    x.left fun child => {child with parent := successor}).modify
    right fun child => {child with parent := successor}
  treeRebalanceUp linked start t.nodes.size

/-- Go 1.27.0 tree.delete, for valid AVL input and the selected node or a nil link. -/
def treeDelete (t : RotationTree) (id : Nat) : Except String RotationTree := do
  if id = 0 then throw "missing"
  let x := t.node id
  let changed ←
    if x.left = 0 || x.right = 0 then do
      let fresh := if x.left = 0 then x.right else x.left
      let replaced ← treeReplaceChild t x.parent id fresh
      treeRebalanceUp replaced x.parent t.nodes.size
    else treeDeleteSwap t id
  return changed.modify id fun _ => {height := -1, balance := -100}

theorem treeDeleteMin_leftmost (t : RotationTree) (id fuel : Nat)
    (leftmost : (t.node id).left = 0) :
    treeDeleteMin t id (fuel + 1) =
      (treeReplaceChild t (t.node id).parent id (t.node id).right).map (fun next => (id, next)) := by
  simp [treeDeleteMin, leftmost]
  cases treeReplaceChild t (t.node id).parent id (t.node id).right <;> rfl

theorem treeDelete_missing (t : RotationTree) : treeDelete t 0 = .error "missing" := rfl

private def immediateSuccessor : RotationTree :=
  ⟨2, #[{}, ⟨0, 0, 2, 0, 0⟩, ⟨1, 3, 0, 1, 0⟩, ⟨0, 0, 2, 0, 0⟩]⟩

theorem treeDeleteSwap_immediateSuccessor :
    (treeDeleteSwap immediateSuccessor 2).map (fun t => (t.root, (t.node 1).parent)) =
      .ok (3, 3) := rfl

end GoLean.Go.Token

import GoLean.Go.Token.TreeRotations

namespace GoLean.Go.Token

/-- Go 1.27.0 src/go/token/tree.go:239–264. Fuel bounds a walk over
a finite acyclic ancestor chain. Child metadata is assumed valid. -/
def treeRebalanceUp (t : RotationTree) (id : Nat) : Nat → Except String RotationTree
  | 0 => .ok t
  | fuel + 1 => do
    if id = 0 then return t
    let old := (t.node id).height
    let changed := t.update id
    let node := changed.node id
    let (top, after) ←
      if node.balance = -2 then do
        let rotated ← if (changed.node node.left).balance = 1 then
          (treeRotateLeft changed node.left).map Prod.snd else .ok changed
        treeRotateRight rotated id
      else if node.balance = 2 then do
        let rotated ← if (changed.node node.right).balance = -1 then
          (treeRotateRight changed node.right).map Prod.snd else .ok changed
        treeRotateLeft rotated id
      else .ok (id, changed)
    if (after.node top).height = old then return after
    treeRebalanceUp after (after.node top).parent fuel

/-- Go 1.27.0 src/go/token/tree.go:323–339. The caller supplies
the insertion link from locate. Array IDs represent allocated nodes. -/
def treeSet (t : RotationTree) (id current parent : Nat) (left : Bool) :
    Except String RotationTree :=
  if current = 0 then
    let inserted := t.modify id (fun _ => { parent := parent, height := -1 })
    let attached := if parent = 0 then treeSetRoot inserted id
      else inserted.modify parent (fun p =>
        if left then { p with left := id } else { p with right := id })
    treeRebalanceUp attached id attached.nodes.size
  else .error "occupied"

/-- Go 1.27.0 src/go/token/tree.go:308–320, after interval lookup. -/
def treeAdd (t : RotationTree) (id current parent : Nat) (left : Bool) :
    Except String RotationTree :=
  if current = id then .ok t
  else if current != 0 then .error "overlap"
  else treeSet t id current parent left

theorem treeAdd_duplicate (t : RotationTree) (id parent : Nat) (left : Bool) :
    treeAdd t id id parent left = .ok t := by simp [treeAdd]

theorem treeSet_occupied (t : RotationTree) (id current parent : Nat) (left : Bool)
    (occupied : current ≠ 0) : treeSet t id current parent left = .error "occupied" := by
  simp [treeSet, occupied]

theorem treeRebalanceUp_nil (t : RotationTree) (fuel : Nat) :
    treeRebalanceUp t 0 (fuel + 1) = .ok t := rfl

end GoLean.Go.Token

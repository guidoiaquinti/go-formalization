import GoLean.Go.Token.TreeNodeState

namespace GoLean.Go.Token

structure RotationNode where
  left : Nat := 0
  right : Nat := 0
  parent : Nat := 0
  height : Int := 0
  balance : Int := 0

structure RotationTree where
  root : Nat
  nodes : Array RotationNode

def RotationTree.node (t : RotationTree) (id : Nat) : RotationNode :=
  t.nodes[id]?.getD {}

def RotationTree.modify (t : RotationTree) (id : Nat) (change : RotationNode → RotationNode) :=
  if id = 0 then t else { t with nodes := t.nodes.set! id (change (t.node id)) }

private def setParent (t : RotationTree) (id parent : Nat) :=
  t.modify id fun node => { node with parent := parent }

/-- Go 1.27.0 src/go/token/tree.go:183–188. Identity zero is nil. -/
def treeSetRoot (t : RotationTree) (id : Nat) : RotationTree :=
  setParent {t with root := id} id 0

private def setChild (t : RotationTree) (parent child : Nat) (left : Bool) :=
  let changed := t.modify parent fun node =>
    if left then {node with left := child} else {node with right := child}
  setParent changed child parent

/-- Go 1.27.0 src/go/token/tree.go:217–231. -/
def treeReplaceChild (t : RotationTree) (parent old fresh : Nat) : Except String RotationTree :=
  if parent = 0 then
    if t.root = old then .ok (treeSetRoot t fresh) else .error "corrupt tree"
  else
    let node := t.node parent
    if node.left = old then .ok (setChild t parent fresh true)
    else if node.right = old then .ok (setChild t parent fresh false)
    else .error "corrupt tree"

def RotationTree.update (t : RotationTree) (id : Nat) : RotationTree :=
  let node := t.node id
  let height (child : Nat) := if child = 0 then none else some (t.node child).height
  let (h, b) := nodeUpdate (height node.left) (height node.right)
  t.modify id fun node => {node with height := h, balance := b}

/-- Go 1.27.0 src/go/token/tree.go:268–283. Balance checks are
preconditions here, and all referenced nonzero node IDs are allocated. -/
def treeRotateRight (t : RotationTree) (y : Nat) : Except String (Nat × RotationTree) := do
  let node := t.node y
  let x := node.left
  let middle := (t.node x).right
  let first := setChild t x y false
  let second := setChild first y middle true
  let replaced ← treeReplaceChild second node.parent y x
  return (x, (replaced.update y).update x)

/-- Go 1.27.0 src/go/token/tree.go:288–303. Same preconditions as rotateRight. -/
def treeRotateLeft (t : RotationTree) (x : Nat) : Except String (Nat × RotationTree) := do
  let node := t.node x
  let y := node.right
  let middle := (t.node y).left
  let first := setChild t y x true
  let second := setChild first x middle false
  let replaced ← treeReplaceChild second node.parent x y
  return (y, (replaced.update x).update y)

theorem treeSetRoot_nil (t : RotationTree) : (treeSetRoot t 0).root = 0 := rfl
theorem treeReplaceChild_root (t : RotationTree) (fresh : Nat) :
    treeReplaceChild t 0 t.root fresh = .ok (treeSetRoot t fresh) := by
  simp [treeReplaceChild]

private def rightPair : RotationTree :=
  ⟨1, #[{}, ⟨2, 0, 0, 1, -1⟩, ⟨0, 0, 1, 0, 0⟩]⟩

private def leftPair : RotationTree :=
  ⟨1, #[{}, ⟨0, 2, 0, 1, 1⟩, ⟨0, 0, 1, 0, 0⟩]⟩

theorem treeRotateRight_pair :
    (treeRotateRight rightPair 1).map (fun (id, t) => (id, t.root)) = .ok (2, 2) := rfl
theorem treeRotateLeft_pair :
    (treeRotateLeft leftPair 1).map (fun (id, t) => (id, t.root)) = .ok (2, 2) := rfl

end GoLean.Go.Token

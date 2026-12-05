import GoLean.Go.Token.TreeRotations

namespace GoLean.Go.Token

private def leftmost (tree : RotationTree) : Nat → Nat → Nat
  | 0, id => id
  | fuel + 1, id =>
    let left := (tree.node id).left
    if left = 0 then id else leftmost tree fuel left

private def climb (tree : RotationTree) : Nat → Nat → Nat
  | 0, _ => 0
  | fuel + 1, id =>
    let p := (tree.node id).parent
    if p = 0 then 0
    else if (tree.node p).right == id then climb tree fuel p
    else p

/-- Go 1.27.0 src/go/token/tree.go:169–181. Zero is a nil node ID. -/
def nodeNext (tree : RotationTree) (id : Nat) : Nat :=
  let r := (tree.node id).right
  if r = 0 then climb tree tree.nodes.size id else leftmost tree tree.nodes.size r

/-- Go 1.27.0 src/go/token/tree.go:156–167. -/
def treeNextAfter (tree : RotationTree) (located parent : Nat) (left : Bool) : Nat :=
  if located != 0 then nodeNext tree located
  else if parent == 0 then 0
  else if left then parent else nodeNext tree parent

private def gather (tree : RotationTree) (stop : Int) :
    Nat → Nat → Nat → List Nat
  | 0, _, _ => []
  | fuel + 1, id, index =>
    if id = 0 then []
    else id :: (if Int.ofNat index = stop then []
      else gather tree stop fuel (nodeNext tree id) (index + 1))

/-- Go 1.27.0 src/go/token/tree.go:131–151, for a stable tree. -/
def treeAll (tree : Option RotationTree) (stop : Int) : List Nat :=
  match tree with
  | none => []
  | some t =>
    gather t stop t.nodes.size (leftmost t t.nodes.size t.root) 0

theorem nodeNext_emptyLinks :
    nodeNext ⟨1, #[{}, {}]⟩ 1 = 0 := rfl
theorem treeNextAfter_noParent (tree : RotationTree) (left : Bool) :
    treeNextAfter tree 0 0 left = 0 := rfl
theorem treeAll_nil (stop : Int) : treeAll none stop = [] := rfl

end GoLean.Go.Token

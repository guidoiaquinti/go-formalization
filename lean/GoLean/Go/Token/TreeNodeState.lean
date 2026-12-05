namespace GoLean.Go.Token

/-- Go 1.27.0 src/go/token/tree.go:204–209. -/
def nodeSafeHeight (height : Option Int) : Int := height.getD (-1)

structure NodeLinks where
  left : Option Nat
  right : Option Nat
  childParent : Option Nat

/-- Go 1.27.0 src/go/token/tree.go:190–195. ChildParent
represents the parent link of the candidate child. -/
def nodeSetLeft (links : NodeLinks) (node : Nat) (child : Option Nat) : NodeLinks :=
  { links with left := child, childParent := child.map (fun _ => node) }

/-- Go 1.27.0 src/go/token/tree.go:197–202. -/
def nodeSetRight (links : NodeLinks) (node : Nat) (child : Option Nat) : NodeLinks :=
  { links with right := child, childParent := child.map (fun _ => node) }

private def int32 (value : Int) : Int := (value + 2^31) % 2^32 - 2^31

/-- Go 1.27.0 src/go/token/tree.go:211–216. -/
def nodeUpdate (left right : Option Int) : Int × Int :=
  let l := nodeSafeHeight left
  let r := nodeSafeHeight right
  (int32 (max l r + 1), int32 (r - l))

theorem nodeSafeHeight_nil : nodeSafeHeight none = -1 := rfl
theorem nodeSetLeft_keepsRight (links : NodeLinks) (node : Nat) (child : Option Nat) :
    (nodeSetLeft links node child).right = links.right := rfl
theorem nodeSetRight_keepsLeft (links : NodeLinks) (node : Nat) (child : Option Nat) :
    (nodeSetRight links node child).left = links.left := rfl
theorem nodeUpdate_leaf : nodeUpdate none none = (0, 0) := by decide

end GoLean.Go.Token

namespace GoLean.Go.Types.NewTypeNameLazy

structure TypeName where
  identity : Nat
  position : Nat
  packageIdentity : Option Nat
  name : String
  typeIdentity : Nat

structure Named where
  identity : Nat
  objectIdentity : Nat
  loader : Option Nat
  state : Nat
  rhs : Option Nat
  methodCount : Nat

structure Result where
  object : TypeName
  named : Named
  next : Nat
  callbackCalls : Nat

/-- Go 1.27.0, go/types/object.go:257–264 and named.go:326–336.
Allocate and link the two descriptors and store the loader without
invoking it. Descriptor identities are local to the observation. -/
def newTypeNameLazy (next position : Nat) (pkg : Option Nat) (name : String) (loader : Option Nat) :
    Result :=
  ⟨⟨next, position, pkg, name, next + 1⟩,
    ⟨next + 1, next, loader, 0, none, 0⟩, next + 2, 0⟩

theorem exact_object (next pos : Nat) (pkg : Option Nat) (name : String) (loader : Option Nat) :
    (newTypeNameLazy next pos pkg name loader).object = ⟨next, pos, pkg, name, next + 1⟩ := rfl

theorem deferred_initial_state (next pos : Nat) (pkg : Option Nat) (name : String) (loader : Option Nat) :
    let result := newTypeNameLazy next pos pkg name loader
    result.named = ⟨next + 1, next, loader, 0, none, 0⟩ ∧ result.callbackCalls = 0 := by
  exact ⟨rfl, rfl⟩

theorem mutually_linked (next pos : Nat) (pkg : Option Nat) (name : String) (loader : Option Nat) :
    let result := newTypeNameLazy next pos pkg name loader
    result.object.typeIdentity = result.named.identity ∧
      result.named.objectIdentity = result.object.identity := by
  exact ⟨rfl, rfl⟩

theorem two_fresh_objects (next pos : Nat) (pkg : Option Nat) (name : String) (loader : Option Nat) :
    let first := newTypeNameLazy next pos pkg name loader
    let second := newTypeNameLazy first.next pos pkg name loader
    first.object.identity ≠ second.object.identity ∧ first.named.identity ≠ second.named.identity := by
  simp [newTypeNameLazy]

end GoLean.Go.Types.NewTypeNameLazy

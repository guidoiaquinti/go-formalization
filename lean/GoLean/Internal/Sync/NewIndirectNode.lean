namespace GoLean.Internal.Sync

structure IndirectNode (α : Type) where
  parent : Option α
  isEntry : Bool
  dead : Bool
  children : List (Option α)

/-- Go 1.27.0 internal/sync/hashtriemap.go:535–551. -/
def newIndirectNode (parent : Option α) : IndirectNode α :=
  ⟨parent, false, false, List.replicate 16 none⟩

theorem newIndirectNode_parent (parent : Option α) :
    (newIndirectNode parent).parent = parent := rfl

theorem newIndirectNode_empty (parent : Option α) :
    (newIndirectNode parent).isEntry = false ∧ (newIndirectNode parent).dead = false ∧
      (newIndirectNode parent).children = List.replicate 16 none := ⟨rfl, rfl, rfl⟩

structure EntryNode (κ υ : Type) where
  key : κ
  value : υ
  isEntry : Bool
  overflow : Option Unit

/-- Go 1.27.0 internal/sync/hashtriemap.go:571–577. -/
def newEntryNode (key : κ) (value : υ) : EntryNode κ υ :=
  ⟨key, value, true, none⟩

theorem newEntryNode_fields (key : κ) (value : υ) :
    newEntryNode key value = ⟨key, value, true, none⟩ := rfl

/-- Go 1.27.0 internal/sync/hashtriemap.go:553–561.
The inputs are the child slots observed by the atomic loads. -/
def indirectEmpty (children : List (Option α)) : Bool :=
  children.countP Option.isSome == 0

theorem indirectEmpty_allNil (count : Nat) :
    indirectEmpty (List.replicate count (none : Option α)) = true := by
  simp [indirectEmpty]

theorem indirectEmpty_occupiedHead (child : α) (rest : List (Option α)) :
    indirectEmpty (some child :: rest) = false := by
  simp [indirectEmpty]

end GoLean.Internal.Sync

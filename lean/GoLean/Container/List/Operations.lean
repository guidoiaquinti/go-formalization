namespace GoLean.Container.LinkedList

/-- Go 1.27.0, src/container/list/list.go:66. -/
def listLen (header : Option Int) : Option Int := header

theorem listLen_stored (length : Int) : listLen (some length) = some length := rfl
theorem listLen_nil : listLen none = none := rfl

/-- The receiver contains the forward pointer and its owner's sentinel, if any. -/
structure NextFields where
  next : Nat
  sentinel : Option Nat

/-- A missing outer option represents a panic. Pointer token zero represents nil.
Go 1.27.0, src/container/list/list.go:31–36. -/
def elementNext : Option NextFields → Option Nat
  | none => none
  | some ⟨_, none⟩ => some 0
  | some ⟨next, some sentinel⟩ => some (if next = sentinel then 0 else next)

theorem elementNext_noOwner (next : Nat) :
    elementNext (some ⟨next, none⟩) = some 0 := rfl

theorem elementNext_end (sentinel : Nat) :
    elementNext (some ⟨sentinel, some sentinel⟩) = some 0 := by
  simp [elementNext]

theorem elementNext_link (next sentinel : Nat) (different : next ≠ sentinel) :
    elementNext (some ⟨next, some sentinel⟩) = some next := by
  simp [elementNext, different]

theorem elementNext_nil : elementNext none = none := rfl

/-- Zero-value and initialized lists project to their ordered element payloads. -/
inductive BackState where
  | zero
  | initialized (entries : List Int)

/-- The allocated element is the new tail. Both insertion branches retain the
existing order and append the supplied payload, reflecting lazyInit followed by
insertValue after root.prev in Go 1.27.0, src/container/list/list.go:85–105,150–153. -/
def pushBack (value : Int) : Option BackState → Option (List Int × Int)
  | none => none
  | some .zero => some ([value], value)
  | some (.initialized entries) => some (entries ++ [value], value)

theorem pushBack_appends (entries : List Int) (value : Int) :
    pushBack value (some (.initialized entries)) = some (entries ++ [value], value) := rfl
theorem pushBack_zero (value : Int) : pushBack value (some .zero) = some ([value], value) := rfl
theorem pushBack_nil (value : Int) : pushBack value none = none := rfl

end GoLean.Container.LinkedList

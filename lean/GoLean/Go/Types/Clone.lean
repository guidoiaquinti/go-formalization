namespace GoLean.Go.Types.Clone

structure PointerView (α : Type) where
  identity : Option Nat
  value : α

/-- Go 1.27.0, go/types/predicates.go:565–569. The outer option
represents a nil pointer, which panics on dereference. The identity
token is absent for zero-sized values, whose pointer identity is
unspecified, and otherwise denotes storage relative to the source.
Copying the value preserves all reference identities inside it. -/
def clone (input : Option (PointerView α)) : Option (PointerView α) :=
  input.map fun ptr => ⟨ptr.identity.map (· + 1), ptr.value⟩

theorem clone_nil : clone (α := α) none = none := rfl

theorem clone_shallow (input : PointerView α) :
    (clone (some input)).map PointerView.value = some input.value := rfl

theorem clone_separate (identity : Nat) (value : α) :
    ∃ copy, clone (some ⟨some identity, value⟩) = some copy ∧ copy.identity ≠ some identity := by
  refine ⟨⟨some (identity + 1), value⟩, rfl, ?_⟩
  exact fun eq => Nat.ne_of_gt (Nat.lt_succ_self identity) (Option.some.inj eq)

end GoLean.Go.Types.Clone

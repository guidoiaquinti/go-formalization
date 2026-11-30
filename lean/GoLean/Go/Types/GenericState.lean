import GoLean.Go.Types.TypeSetViews

namespace GoLean.Go.Types.GenericState

/-- The named view is the result of asNamed after alias traversal. -/
structure NamedView where
  hasObject : Bool
  instantiated : Bool
  parameterCount : Nat

structure AliasView where
  hasParameterList : Bool
  hasArgumentList : Bool

/-- go/types/predicates.go:143 tests the original alias first. A nongeneric
    alias may still resolve to an uninstantiated generic named type. -/
def isGeneric (alias : Option AliasView) (named : Option NamedView) : Bool :=
  if alias.any (fun a => a.hasParameterList && !a.hasArgumentList) then true
  else named.any (fun n => n.hasObject && !n.instantiated && n.parameterCount > 0)

inductive BoundView where
  | absent
  | other
  | interface (computed : Option TypeSetViews.TypeSet)

/-- None denotes that alias resolution does not yield a live type parameter. -/
def hasEmptyTypeset (parameter : Option BoundView) : Bool :=
  match parameter with
  | some (.interface (some set)) => TypeSetViews.isEmpty set
  | _ => false

theorem isGeneric_alias_shortCircuit (n : Option NamedView) :
    isGeneric (some ⟨true, false⟩) n = true := rfl

theorem isGeneric_named_instance (hasObject : Bool) (count : Nat) :
    isGeneric none (some ⟨hasObject, true, count⟩) = false := by
  cases hasObject <;> rfl

theorem hasEmptyTypeset_uncomputed :
    hasEmptyTypeset (some (.interface none)) = false := rfl

theorem hasEmptyTypeset_computed :
    hasEmptyTypeset (some (.interface (some ⟨some [], false, 0⟩))) = true := rfl

end GoLean.Go.Types.GenericState

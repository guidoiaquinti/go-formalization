namespace GoLean.Container.Ring

/-- Pointer identities of the two links on the receiver, with absent links
represented by none. The payload is retained even during lazy initialization. -/
structure NeighborNode where
  next : Option Nat
  prev : Option Nat
  payload : Bool
  deriving DecidableEq

inductive NeighborOutcome where
  | panic
  | returned (identity : Option Nat) (after : NeighborNode)
  deriving DecidableEq

private def selfLink (receiver : Nat) (payload : Bool) : NeighborNode :=
  ⟨some receiver, some receiver, payload⟩

/-- Go 1.27.0, src/container/ring/ring.go:25–30. -/
def ringNext (receiver : Nat) : Option NeighborNode → NeighborOutcome
  | none => .panic
  | some node =>
    match node.next with
    | none => .returned (some receiver) (selfLink receiver node.payload)
    | some next => .returned (some next) node

/-- Go 1.27.0, src/container/ring/ring.go:33–38. Prev also tests the forward link. -/
def ringPrev (receiver : Nat) : Option NeighborNode → NeighborOutcome
  | none => .panic
  | some node =>
    match node.next with
    | none => .returned (some receiver) (selfLink receiver node.payload)
    | some _ => .returned node.prev node

theorem ringNext_nil (r : Nat) : ringNext r none = .panic := rfl
theorem ringPrev_nil (r : Nat) : ringPrev r none = .panic := rfl

theorem ringNext_unlinked (r : Nat) (prev : Option Nat) (payload : Bool) :
    ringNext r (some ⟨none, prev, payload⟩) =
      .returned (some r) ⟨some r, some r, payload⟩ := rfl

theorem ringPrev_unlinked (r : Nat) (prev : Option Nat) (payload : Bool) :
    ringPrev r (some ⟨none, prev, payload⟩) =
      .returned (some r) ⟨some r, some r, payload⟩ := rfl

theorem ringNext_linked (r next : Nat) (prev : Option Nat) (payload : Bool) :
    ringNext r (some ⟨some next, prev, payload⟩) =
      .returned (some next) ⟨some next, prev, payload⟩ := rfl

theorem ringPrev_linked (r next : Nat) (prev : Option Nat) (payload : Bool) :
    ringPrev r (some ⟨some next, prev, payload⟩) =
      .returned prev ⟨some next, prev, payload⟩ := rfl

end GoLean.Container.Ring

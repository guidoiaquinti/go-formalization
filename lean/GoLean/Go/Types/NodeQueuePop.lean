namespace GoLean.Go.Types.NodeQueuePop

/-- Slice header and shared node state. Slot values are node identities. -/
structure State where
  live : Nat
  capacity : Nat
  backing : Nat → Nat
  cachedIndex : Nat → Int

def pop (before : State) : Nat × State :=
  let last := before.live - 1
  let node := before.backing last
  let resetIndex key := if key = node then -1 else before.cachedIndex key
  (node, { before with live := last, cachedIndex := resetIndex })

theorem nonempty (before : State) (last : Nat) (live : before.live = last + 1) :
    let (returned, after) := pop before
    returned = before.backing last ∧
    after.live = last ∧
    after.capacity = before.capacity ∧
    after.backing = before.backing ∧
    after.cachedIndex (before.backing last) = -1 ∧
    ∀ key, key ≠ before.backing last → after.cachedIndex key = before.cachedIndex key := by
  simp [pop, live]
  intro key different equal
  exact False.elim (different equal)

end GoLean.Go.Types.NodeQueuePop

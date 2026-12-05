namespace GoLean.Sync

/-- Go 1.27.0 src/sync/pool.go:132–155 on a selected local, without race
instrumentation. The result carries the remaining shared queue and whether
New was called. The private slot is always cleared. -/
def poolGet (privateSlot : Option α) (shared : List α) (slow : Option α)
    (newValue : Option (Option α)) : Option α × List α × Bool :=
  match privateSlot, shared with
  | some x, _ => (some x, shared, false)
  | none, x :: rest => (some x, rest, false)
  | none, [] =>
    match slow, newValue with
    | some x, _ => (some x, [], false)
    | none, some x => (x, [], true)
    | none, none => (none, [], false)

theorem poolGet_private (x : α) (shared : List α) (slow : Option α)
    (newValue : Option (Option α)) :
    poolGet (some x) shared slow newValue = (some x, shared, false) := rfl

theorem poolGet_shared (x : α) (rest : List α) (slow : Option α)
    (newValue : Option (Option α)) :
    poolGet none (x :: rest) slow newValue = (some x, rest, false) := rfl

theorem poolGet_slow (x : α) (newValue : Option (Option α)) :
    poolGet none [] (some x) newValue = (some x, [], false) := rfl

theorem poolGet_new (x : Option α) :
    poolGet none [] none (some x) = (x, [], true) := rfl

end GoLean.Sync

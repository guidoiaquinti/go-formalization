namespace GoLean.Sync

/-- Go 1.27.0 src/sync/pool.go:100–121, with race instrumentation disabled.
A present value represents a non-nil interface, even with a nil payload.
The private and shared slots describe the local selected by pin. -/
def poolPut (value privateSlot : Option α) (shared : List α) : Option α × List α :=
  match value, privateSlot with
  | none, _ => (privateSlot, shared)
  | some x, none => (some x, shared)
  | some x, some y => (some y, x :: shared)

theorem poolPut_nil (privateSlot : Option α) (shared : List α) :
    poolPut none privateSlot shared = (privateSlot, shared) := rfl

theorem poolPut_vacant (x : α) (shared : List α) :
    poolPut (some x) none shared = (some x, shared) := rfl

theorem poolPut_occupied (x y : α) (shared : List α) :
    poolPut (some x) (some y) shared = (some y, x :: shared) := rfl

end GoLean.Sync

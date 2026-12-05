namespace GoLean.Sync

/-- Go 1.27.0 src/sync/rwmutex.go:233–236, after the atomic reader-count load.
The addition is evaluated only for negative counts, where it fits in int32. -/
def hasWaitingReaders (count : Int) : Bool :=
  decide (count < 0) && decide (count + 2^30 > 0)

theorem hasWaitingReaders_iff (count : Int) :
    hasWaitingReaders count = true ↔ -(2^30) < count ∧ count < 0 := by
  simp only [hasWaitingReaders, Bool.and_eq_true, decide_eq_true_eq]
  omega

end GoLean.Sync

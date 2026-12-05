namespace GoLean.Internal.Sync

/-- Go 1.27.0 src/internal/sync/runtime.go:46 and src/runtime/sema.go:732–735.
The adapter returns the signed nanosecond reading from the runtime clock. -/
def runtimeNanotime (clockReading : Int) : Int :=
  clockReading

theorem runtimeNanotime_bracket (before reading after : Int)
    (started : before ≤ reading) (finished : reading ≤ after) :
    before ≤ runtimeNanotime reading ∧ runtimeNanotime reading ≤ after :=
  ⟨started, finished⟩

end GoLean.Internal.Sync

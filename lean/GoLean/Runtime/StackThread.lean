namespace GoLean.Runtime.StackThread

/-- Bounded writer projection of Go 1.27.0 runtime/mprof.go:1690–1723
for all=false. The supplied bytes represent the already formatted trace. -/
def stack (capacity : Nat) (trace : List Nat) : Nat × List Nat :=
  let written := trace.take capacity
  (written.length, written)

/-- External lock depth and current goroutine linkage with internal depth zero.
Go 1.27.0 runtime/proc.go:5674–5688,5701–5711,5727–5734. -/
def lock (depth : Nat) : Nat × Bool := (depth + 1, true)

def unlock (depth : Nat) : Nat × Bool :=
  let next := depth - 1
  (next, next > 0)

theorem stack_zero (trace : List Nat) : stack 0 trace = (0, []) := by simp [stack]
theorem lock_linked (depth : Nat) : lock depth = (depth + 1, true) := rfl
theorem unlock_final : unlock 1 = (0, false) := rfl
theorem unlock_unlinked : unlock 0 = (0, false) := rfl

end GoLean.Runtime.StackThread

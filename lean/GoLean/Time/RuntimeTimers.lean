namespace GoLean.Time

-- Go 1.27.0 time/sleep.go:16, 44–50 and runtime/time.go:394–441.
-- Scoped to callback timers with no channel inside one synctest bubble.
inductive CallbackTimerPhase where
  | active | expired | stopped
  deriving DecidableEq

def syncTimer (channel : Option Nat) : Option Nat := channel

structure RuntimeTimerPlan where
  deadline : Nat
  period : Nat
  argument : Nat

def newRuntimeTimer (now delay period argument : Nat) : RuntimeTimerPlan :=
  ⟨now + delay, period, argument⟩

def stopRuntimeTimer (phase : CallbackTimerPhase) : Bool :=
  phase == .active

def resetRuntimeTimer (phase : CallbackTimerPhase) (old : RuntimeTimerPlan)
    (now delay period : Nat) : Bool × RuntimeTimerPlan :=
  (phase == .active, newRuntimeTimer now delay period old.argument)

def RuntimeTimerPlan.observed (timer : RuntimeTimerPlan) : List Nat :=
  if timer.period == 0 then [timer.deadline]
  else [timer.deadline, timer.deadline + timer.period]

theorem syncTimer_nil : syncTimer none = none := rfl

theorem syncTimer_keepsIdentity (identity : Nat) : syncTimer (some identity) = some identity := rfl

theorem newRuntimeTimer_periodic (now d period arg : Nat) (positive : period ≠ 0) :
    (newRuntimeTimer now d period arg).observed = [now + d, now + d + period] := by
  simp [newRuntimeTimer, RuntimeTimerPlan.observed, positive]

theorem stopRuntimeTimer_expired : stopRuntimeTimer .expired = false := rfl

theorem stopRuntimeTimer_active : stopRuntimeTimer .active = true := rfl

theorem resetRuntimeTimer_stopped (old : RuntimeTimerPlan) (now d period : Nat) :
    resetRuntimeTimer .stopped old now d period = (false, ⟨now + d, period, old.argument⟩) := rfl

end GoLean.Time

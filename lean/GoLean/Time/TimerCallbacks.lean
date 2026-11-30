import GoLean.Time.TimerConstructors

namespace GoLean.Time

inductive CallbackKind where
  | function | absent | namedFunction | other

inductive CallbackDispatch where
  | spawn | typeAssertion

/-- Go 1.27.0 src/time/sleep.go:181–183. The exact func() assertion
    precedes launch. The sequence and time arguments do not affect dispatch.
    A typed nil func() is excluded because its invocation is a goroutine panic. -/
def goFunc (arg : CallbackKind) (_seq : Nat) (_delta : Int) : CallbackDispatch :=
  match arg with
  | .function => .spawn
  | _ => .typeAssertion

structure CallbackTimer where
  deadline : Int
  hasChannel : Bool
  period : Int
  dispatch : CallbackDispatch

/-- Go 1.27.0 src/time/sleep.go:177–179. A function timer uses the
    same deadline helper as a channel timer but no channel and no period. -/
def afterFunc (now duration : Int) : CallbackTimer :=
  ⟨(newTimerPlan now duration).deadline, false, 0, goFunc .function 0 0⟩

/-- Delivery in the serial fake-clock domain, including a successful Stop
    before a positive deadline. -/
def CallbackTimer.delivery (timer : CallbackTimer) (canceled : Bool) : Option Int :=
  if canceled then none else
    match timer.dispatch with
    | .spawn => some timer.deadline
    | .typeAssertion => none

theorem goFunc_ignoresTimerArgs (seq : Nat) (delta : Int) :
    goFunc .function seq delta = .spawn ∧
    goFunc .namedFunction seq delta = .typeAssertion := ⟨rfl, rfl⟩

theorem afterFunc_nonpositive (now duration : Int) (h : duration ≤ 0) :
    (afterFunc now duration).delivery false = some now := by
  simp [afterFunc, CallbackTimer.delivery, newTimerPlan, goFunc, h]

theorem afterFunc_noChannel (now duration : Int) :
    (afterFunc now duration).hasChannel = false ∧ (afterFunc now duration).period = 0 := ⟨rfl, rfl⟩

end GoLean.Time

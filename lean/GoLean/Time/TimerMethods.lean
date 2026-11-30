import GoLean.Time.TimerConstructors

namespace GoLean.Time

inductive TimerPhase where
  | zero | active | due | stopped | received
  deriving DecidableEq

/-- Go 1.27.0 src/time/sleep.go:85–90. For synchronous timer channels a
    due value that has not been received is still cancelable. -/
def timerStop (phase : TimerPhase) : Except String Bool :=
  if phase == .zero then .error "time: Stop called on uninitialized Timer"
  else .ok (phase == .active || phase == .due)

/-- Go 1.27.0 src/time/sleep.go:138–144. The return bit describes the prior
    schedule. The replacement is a one-shot deadline in all live phases. -/
def timerReset (phase : TimerPhase) (now duration : Int) : Except String (Bool × TimerPlan) :=
  if phase == .zero then .error "time: Reset called on uninitialized Timer"
  else .ok (phase == .active || phase == .due, newTimerPlan now duration)

/-- Go 1.27.0 src/time/tick.go:53–61. A zero Ticker is left alone.
    A live ticker stops delivering, without closing its channel. -/
def tickerStop (phase : TimerPhase) : Option Unit :=
  if phase == .zero then none else some ()

/-- Go 1.27.0 src/time/tick.go:66–74. Interval validation precedes the
    receiver initialization check. Both the first deadline and period change. -/
def tickerReset (phase : TimerPhase) (now duration : Int) : Except String TimerPlan :=
  if duration ≤ 0 then .error "non-positive interval for Ticker.Reset"
  else if phase == .zero then .error "time: Reset called on uninitialized Ticker"
  else .ok ⟨now + duration, duration, 0⟩

theorem timerStop_due : timerStop .due = .ok true := rfl

theorem timerReset_received (now duration : Int) :
    timerReset .received now duration = .ok (false, newTimerPlan now duration) := rfl

theorem tickerStop_zero : tickerStop .zero = none := rfl

theorem tickerReset_invalid (phase : TimerPhase) (now duration : Int) (h : duration ≤ 0) :
    tickerReset phase now duration = .error "non-positive interval for Ticker.Reset" := by
  simp [tickerReset, h]

end GoLean.Time

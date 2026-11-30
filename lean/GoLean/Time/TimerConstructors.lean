namespace GoLean.Time

structure TimerPlan where
  deadline : Int
  period : Int
  capacity : Nat

/-- Go 1.27.0 src/time/sleep.go:24–35, 110–115. A channel timer is
    one-shot. The domain uses a positive fake clock and in-range deadlines. -/
def newTimerPlan (now duration : Int) : TimerPlan :=
  ⟨if duration ≤ 0 then now else now + duration, 0, 0⟩

/-- Go 1.27.0 src/time/sleep.go:169–171. After exposes the one-shot channel. -/
def afterPlan (now duration : Int) : TimerPlan :=
  newTimerPlan now duration

/-- Go 1.27.0 src/time/tick.go:36–47. A nonpositive interval panics.
    Otherwise the same interval determines the deadline and period. -/
def newTickerPlan (now duration : Int) : Option TimerPlan :=
  if duration ≤ 0 then none else some ⟨now + duration, duration, 0⟩

/-- Go 1.27.0 src/time/tick.go:86–91. A missing plan denotes the nil
    channel returned by Tick for a nonpositive interval. -/
def tickPlan (now duration : Int) : Option TimerPlan :=
  if duration ≤ 0 then none else newTickerPlan now duration

/-- The observed timestamps when the caller receives each next event
    without other runnable work. No second event exists for a one-shot. -/
def TimerPlan.firstTwo (p : TimerPlan) : List Int :=
  if p.period == 0 then [p.deadline] else [p.deadline, p.deadline + p.period]

theorem newTimerPlan_immediate (now duration : Int) (h : duration ≤ 0) :
    (newTimerPlan now duration).firstTwo = [now] := by
  simp [newTimerPlan, TimerPlan.firstTwo, h]

theorem afterPlan_oneShot (now duration : Int) :
    (afterPlan now duration).firstTwo = [if duration ≤ 0 then now else now + duration] := rfl

theorem newTickerPlan_invalid (now duration : Int) (h : duration ≤ 0) :
    newTickerPlan now duration = none := by simp [newTickerPlan, h]

theorem tickPlan_positive (now duration : Int) (h : 0 < duration) :
    (tickPlan now duration).map TimerPlan.firstTwo =
      some [now + duration, now + duration + duration] := by
  simp [tickPlan, newTickerPlan, TimerPlan.firstTwo, Int.not_le.mpr h, Int.ne_of_gt h]

end GoLean.Time

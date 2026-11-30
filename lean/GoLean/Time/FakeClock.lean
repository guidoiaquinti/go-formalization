namespace GoLean.Time

/-- The selected runtime clock is supplied by the caller. Clock sampling
    on a real platform is outside this model. -/
def runtimeNano (bubbleTime : Option Int) (realSample : Int) : Int :=
  bubbleTime.getD realSample

def runtimeNow (bubbleTime : Option Int) (realSample : Int × Int × Int) : Int × Int × Int :=
  match bubbleTime with
  | some nano => (nano.tdiv 1000000000, nano.tmod 1000000000, 0)
  | none => realSample

def runtimeIsBubbled (bubbleTime : Option Int) : Bool :=
  bubbleTime.isSome

/-- The fake clock with one sleeping goroutine and no other timers. -/
def sleepFakeClock (now duration : Int) : Int :=
  now + max 0 duration

theorem runtimeNano_usesBubble (now platform : Int) :
    runtimeNano (some now) platform = now := rfl

theorem runtimeNow_rollover :
    runtimeNow (some 2000000001) (0,0,0) = (2,1,0) := rfl

theorem runtimeIsBubbled_outside :
    runtimeIsBubbled none = false := rfl

theorem sleepFakeClock_nonpositive (now : Int) :
    sleepFakeClock now (-1) = now := by
  have h : max (0 : Int) (-1) = 0 := by decide
  simp [sleepFakeClock, h]

end GoLean.Time

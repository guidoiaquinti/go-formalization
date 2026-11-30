namespace GoLean.Time

-- Go 1.27.0 src/time/time.go:1318 and src/runtime/timestub.go:26.
structure RealClockSample where
  seconds : Int
  nanos : Nat
  monotonic : Int
  deriving DecidableEq

-- Wall and monotonic sources supply this triple. The legacy linkname
-- reads those sources even when the caller has a synctest clock.
def now (real : RealClockSample) (_fake : Option RealClockSample) : RealClockSample := real

theorem now_keepsRealClock (real : RealClockSample) (fake : Option RealClockSample) :
    now real fake = real := rfl

-- Go 1.27.0 src/time/sys_unix.go:16–25.
inductive InterruptEffect where
  | noSignal
  | selfSIGCHLD

def interrupt (wasi : Bool) : InterruptEffect :=
  if wasi then .noSignal else .selfSIGCHLD

theorem interrupt_unix : interrupt false = .selfSIGCHLD := rfl

end GoLean.Time

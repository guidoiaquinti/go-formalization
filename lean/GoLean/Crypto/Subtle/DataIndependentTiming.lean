namespace GoLean.Crypto.Subtle.DataIndependentTiming

/-- Models the goroutine's active DIT state on a supported system.
The returned value says whether the state was already enabled. -/
def setDITEnabled (active : Bool) : Bool × Bool := (true, active)

def setDITDisabled (_active : Bool) : Bool := false

structure Outcome where
  trace : List Bool
  failure : Nat
  active : Bool

/-- Go 1.27.0 crypto/subtle/dit.go:40.
Callback failure still runs the cleanup. -/
def withDataIndependentTiming (supported active : Bool) (body : Bool → Outcome) : Outcome :=
  if !supported then body active
  else
    let (inside, already) := setDITEnabled active
    let result := body inside
    if already then result else { result with active := setDITDisabled result.active }

theorem setDITEnabled_returnsPrevious (active : Bool) : (setDITEnabled active).2 = active := rfl

theorem setDITDisabled_clears (active : Bool) : setDITDisabled active = false := rfl

theorem withDataIndependentTiming_restores (body : Bool → Outcome) :
    (withDataIndependentTiming true false body).active = false := rfl

end GoLean.Crypto.Subtle.DataIndependentTiming

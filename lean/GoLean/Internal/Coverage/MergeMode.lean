namespace GoLean.Internal.Coverage.Cmerge

structure ModeState where
  counterMode : Nat
  counterGranularity : Nat
  policy : Nat
  overflow : Bool

def mode (state : ModeState) : Nat := state.counterMode

def granularity (state : ModeState) : Nat := state.counterGranularity

def setModeMergePolicy (state : ModeState) (policy : Nat) : ModeState :=
  {state with policy := policy}

/-- Go 1.27.0 internal/coverage/cmerge/merge.go:89–113. Error codes
1 and 2 distinguish granularity and strict mode clashes. -/
def setModeAndGranularity (state : ModeState) (newMode newGranularity : Nat) :
    ModeState × Nat :=
  if state.counterMode == 0 then
    ({state with counterMode := newMode, counterGranularity := newGranularity},0)
  else if state.counterGranularity != newGranularity then (state,1)
  else if state.counterMode != newMode && state.policy == 0 then (state,2)
  else ({state with counterMode := max state.counterMode newMode},0)

def resetModeAndGranularity (state : ModeState) : ModeState :=
  ⟨0,0,state.policy,false⟩

theorem mode_value (state : ModeState) : mode state = state.counterMode := rfl
theorem granularity_value (state : ModeState) : granularity state = state.counterGranularity := rfl

theorem setModeMergePolicy_fields (state : ModeState) (policy : Nat) :
    setModeMergePolicy state policy = ⟨state.counterMode,state.counterGranularity,policy,state.overflow⟩ := rfl

theorem setModeAndGranularity_clash (state : ModeState) (newMode newGranularity : Nat)
    (initialized : state.counterMode ≠ 0) (different : state.counterGranularity ≠ newGranularity) :
    setModeAndGranularity state newMode newGranularity = (state,1) := by
  simp [setModeAndGranularity, initialized, different]

theorem resetModeAndGranularity_fields (state : ModeState) :
    resetModeAndGranularity state = ⟨0,0,state.policy,false⟩ := rfl

end GoLean.Internal.Coverage.Cmerge

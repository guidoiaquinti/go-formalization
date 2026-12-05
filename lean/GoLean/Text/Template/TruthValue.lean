namespace GoLean.Text.Template

/-- Inputs retain the observation made by each reflection branch. -/
inductive TruthValue where
  | invalid
  | length (count : Nat)
  | boolean (value : Bool)
  | number (nonzero : Bool)
  | nilable (isNil : Bool)
  | structureValue
  | unsupported

/-- Go 1.27.0, text/template/exec.go:324. The second result reports
whether the branch supplies a meaningful truth value. -/
def reflectedTruth : TruthValue → Bool × Bool
  | .invalid => (false, true)
  | .length count => (decide (count > 0), true)
  | .boolean value => (value, true)
  | .number nonzero => (nonzero, true)
  | .nilable isNil => (!isNil, true)
  | .structureValue => (true, true)
  | .unsupported => (false, false)

/-- The public wrapper sees the dynamic value of a non-nil interface.
An absent dynamic value is reflected as invalid. -/
def dynamicTruth (value : Option TruthValue) : Bool × Bool :=
  reflectedTruth (value.getD .invalid)

private def falseValue : TruthValue → Bool
  | .invalid | .unsupported => true
  | .length count => count == 0
  | .boolean value | .number value => !value
  | .nilable isNil => isNil
  | .structureValue => false

private def supported : TruthValue → Bool
  | .unsupported => false
  | _ => true

theorem reflectedTruth_spec (value : TruthValue) :
    reflectedTruth value = (!falseValue value, supported value) := by
  cases value <;> simp [reflectedTruth, falseValue, supported]
  case length count => cases count <;> simp

theorem dynamicTruth_nil : dynamicTruth none = (false, true) := rfl

theorem dynamicTruth_some (value : TruthValue) :
    dynamicTruth (some value) = (!falseValue value, supported value) :=
  reflectedTruth_spec value

end GoLean.Text.Template

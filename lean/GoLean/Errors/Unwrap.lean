namespace GoLean.Errors

/-- A successful single-method assertion supplies the outcome of that method.
The outer option represents panic, and the inner option represents a nil result. -/
inductive UnwrapAssertion where
  | mismatch
  | single (outcome : Option (Option Nat))

/-- Go 1.27.0 src/errors/wrap.go:17–25. The count records delegate calls. -/
def unwrapError : UnwrapAssertion → Nat × Option (Option Nat)
  | .mismatch => (0, some none)
  | .single outcome => (1, outcome)

theorem unwrapError_mismatch : unwrapError .mismatch = (0, some none) := rfl

theorem unwrapError_single (outcome : Option (Option Nat)) :
    unwrapError (.single outcome) = (1, outcome) := rfl

end GoLean.Errors

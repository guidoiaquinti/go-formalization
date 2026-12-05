namespace GoLean.Runtime.FunctionInfoValid

/-- Pointer-presence projection of the two fields in runtime.funcInfo. -/
def valid (hasFunction _hasModule : Bool) : Bool :=
  hasFunction

theorem valid_eq_true_iff (hasFunction hasModule : Bool) :
    valid hasFunction hasModule = true ↔ hasFunction = true := by
  rfl

end GoLean.Runtime.FunctionInfoValid

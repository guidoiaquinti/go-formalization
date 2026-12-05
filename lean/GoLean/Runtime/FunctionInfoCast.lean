namespace GoLean.Runtime.FunctionInfoCast

/-- Pointer identities are opaque. The cast preserves nil and any live address. -/
def asFunc (address : Option Nat) (_hasModule : Bool) : Option Nat :=
  address

theorem asFunc_identity (address : Option Nat) (hasModule : Bool) :
    asFunc address hasModule = address := rfl

end GoLean.Runtime.FunctionInfoCast

import GoLean.Go.Types.AliasResolution
import GoLean.Go.Types.BasicPredicates

namespace GoLean.Go.Types.InterfaceProjection

inductive Underlying
  | panic
  | other (id : Nat)
  | interface (id : Nat) (nonNil : Bool)
  | pointer (id : Nat) (baseInterface : Option Bool)

structure View where
  named : Nat
  parameter : Bool
  under : Underlying
  cached : Nat := 0

def View.terminal (t : View) : AliasResolution.Link :=
  if t.named == 0 then .nilType else .named t.named

def View.predicateView (t : View) : BasicPredicates.View :=
  let tag := if t.parameter then .parameter else if t.named != 0 then .named else .other
  let under := match t.under with
    | .panic => .panics
    | .interface .. => .interface
    | _ => .other
  ⟨none, tag, 0, under⟩

/-- Go 1.27.0 go/types/unify.go:276–281. The result token is zero for a nil pointer. -/
def asInterface (t : View) : Option Nat :=
  if BasicPredicates.isTypeParam t.predicateView then some 0 else
    match t.under with
    | .panic => none
    | .interface id true => some id
    | _ => some 0

theorem asInterface_parameter (u : Underlying) :
    asInterface ⟨0, true, u, 0⟩ = some 0 := rfl

/-- Go 1.27.0 go/types/lookup.go:565–568. The base lookup is projected. -/
def isInterfacePtr (t : View) : Option Bool :=
  match t.under with
  | .panic => none
  | .pointer _ baseInterface => baseInterface
  | _ => some false

theorem isInterfacePtr_no_base (id : Nat) :
    isInterfacePtr ⟨0, false, .pointer id none, 0⟩ = none := rfl

/-- Go 1.27.0 go/types/named.go:822–827. Named types use the cached field. -/
def safeUnderlying (t : View) : Option Nat :=
  if (AliasResolution.asNamed t.terminal).isSome then some t.cached else
    match t.under with
    | .panic => none
    | .other id | .interface id _ | .pointer id _ => some id

theorem safeUnderlying_cached (id : Nat) (u : Underlying) :
    safeUnderlying ⟨1, false, u, id⟩ = some id := rfl

end GoLean.Go.Types.InterfaceProjection

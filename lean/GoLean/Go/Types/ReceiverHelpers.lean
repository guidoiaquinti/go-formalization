namespace GoLean.Go.Types.ReceiverHelpers

inductive Base
  | invalid
  | nonStruct (identity : Nat)
  | structureType (identity : Nat)

inductive Underlying
  | panics
  | nonPointer
  | nilPointer
  | pointer (base : Base)

structure View where
  identity : Nat
  direct : Option Base
  underlying : Underlying

private def baseIdentity : Base → Nat
  | .invalid => 90
  | .nonStruct id | .structureType id => id

/-- The direct descriptor is the nonnil Pointer result of Unalias. -/
def deref (v : View) : Nat × Bool :=
  match v.direct with
  | none => (v.identity, false)
  | some p => (baseIdentity p, true)

def isPointer (v : View) : Option Bool :=
  match v.underlying with
  | .panics => none
  | .nilPointer | .pointer _ => some true
  | .nonPointer => some false

def derefStructPtr (v : View) : Option Nat :=
  match v.underlying with
  | .panics | .pointer .invalid => none
  | .pointer (.structureType id) => some id
  | _ => some v.identity

def hasPtrRecv (receiver : Option View) (fallback : Bool) : Bool :=
  (receiver.map fun v => (deref v).2).getD fallback

theorem deref_nil_base (id : Nat) (u : Underlying) :
    deref ⟨id, some .invalid, u⟩ = (90, true) := rfl

theorem isPointer_typedNil (id : Nat) :
    isPointer ⟨id, none, .nilPointer⟩ = some true := rfl

theorem derefStructPtr_structure (id base : Nat) (direct : Option Base) :
    derefStructPtr ⟨id, direct, .pointer (.structureType base)⟩ = some base := rfl

theorem hasPtrRecv_uses_signature (v : View) (fallback : Bool) :
    hasPtrRecv (some v) fallback = (deref v).2 := rfl

theorem hasPtrRecv_fallback (fallback : Bool) :
    hasPtrRecv none fallback = fallback := rfl

end GoLean.Go.Types.ReceiverHelpers

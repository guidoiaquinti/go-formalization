namespace GoLean.Go.Types.TypeAndValue

/-- Stored go/types TypeAndValue metadata. Type identity is observed only
    through equality with the canonical Typ[UntypedNil] object. -/
structure Metadata where
  mode : UInt8
  untypedNilIdentity : Bool

def isVoid (v : Metadata) : Bool := v.mode == 1
def isType (v : Metadata) : Bool := v.mode == 3
def isBuiltin (v : Metadata) : Bool := v.mode == 2
def isValue (v : Metadata) : Bool :=
  match v.mode with
  | 4 | 5 | 6 | 7 | 9 | 10 => true
  | _ => false
def isNil (v : Metadata) : Bool := v.mode == 7 && v.untypedNilIdentity
def addressable (v : Metadata) : Bool := v.mode == 5
def assignable (v : Metadata) : Bool := v.mode == 5 || v.mode == 6
def hasOk (v : Metadata) : Bool := v.mode == 9 || v.mode == 6

theorem isVoid_novalue : isVoid ⟨1, false⟩ = true := rfl
theorem isType_typexpr : isType ⟨3, false⟩ = true := rfl
theorem isBuiltin_builtin : isBuiltin ⟨2, false⟩ = true := rfl
theorem isValue_commaerr :
    isValue ⟨10, false⟩ = true ∧ isValue ⟨2, false⟩ = false := ⟨rfl, rfl⟩
theorem isNil_identity :
    isNil ⟨7, true⟩ = true ∧ isNil ⟨7, false⟩ = false ∧ isNil ⟨8, true⟩ = false :=
  ⟨rfl, rfl, rfl⟩
theorem addressable_mapindex :
    addressable ⟨5, false⟩ = true ∧ addressable ⟨6, false⟩ = false := ⟨rfl, rfl⟩
theorem assignable_mapindex : assignable ⟨6, false⟩ = true := rfl
theorem hasOk_commaModes :
    hasOk ⟨6, false⟩ = true ∧ hasOk ⟨9, false⟩ = true ∧ hasOk ⟨10, false⟩ = false :=
  ⟨rfl, rfl, rfl⟩

end GoLean.Go.Types.TypeAndValue

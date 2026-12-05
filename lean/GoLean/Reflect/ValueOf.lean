namespace GoLean.Reflect

/-- An empty interface is either nil or holds a concrete descriptor and payload.
References have fixture-local identities, with zero denoting a typed nil. -/
inductive ValueOfInput where
  | nilInterface
  | scalar (descriptor : Nat) (payload : Int)
  | reference (descriptor identity : Nat) (payload : Int)
  deriving DecidableEq

structure ValueOfResult where
  valid : Bool
  descriptor : Nat
  payload : Int
  nilReference : Bool
  canInterface : Bool
  canAddr : Bool
  canSet : Bool
  identity : Nat

/-- Go 1.27.0, src/reflect/value.go:3157–3165. The nil interface
produces the zero Value. Otherwise unpackEface preserves the dynamic
descriptor and payload without making the Value addressable. -/
def valueOf : ValueOfInput → ValueOfResult
  | .nilInterface => ⟨false, 0, 0, false, false, false, false, 0⟩
  | .scalar descriptor payload => ⟨true, descriptor, payload, false, true, false, false, 0⟩
  | .reference descriptor identity payload =>
    ⟨true, descriptor, payload, identity == 0, true, false, false, identity⟩

theorem valueOf_nil :
    valueOf .nilInterface = ⟨false, 0, 0, false, false, false, false, 0⟩ := rfl

theorem valueOf_scalar (descriptor : Nat) (payload : Int) :
    let result := valueOf (.scalar descriptor payload)
    result.descriptor = descriptor ∧ result.payload = payload ∧ result.valid = true ∧
      result.canInterface = true ∧ result.canAddr = false ∧ result.canSet = false := by
  simp [valueOf]

theorem valueOf_reference (descriptor identity : Nat) (payload : Int) :
    let result := valueOf (.reference descriptor identity payload)
    result.descriptor = descriptor ∧ result.identity = identity ∧ result.payload = payload ∧
      result.nilReference = (identity == 0) ∧ result.valid = true ∧ result.canSet = false := by
  simp [valueOf]

theorem valueOf_typed_nil (descriptor : Nat) :
    let result := valueOf (.reference descriptor 0 0)
    result.valid = true ∧ result.nilReference = true ∧ result.canInterface = true := by
  simp [valueOf]

end GoLean.Reflect

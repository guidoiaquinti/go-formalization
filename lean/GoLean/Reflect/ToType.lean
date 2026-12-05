namespace GoLean.Reflect.ToType

inductive TypeInterface where
  | nilInterface
  | rtype (descriptorIdentity : Nat)

/-- Go 1.27.0, src/reflect/type.go:2822–2827. The gc implementation
guards nil before converting the ABI descriptor to a reflect.Type. -/
def toType : Option Nat → TypeInterface
  | none => .nilInterface
  | some identity => .rtype identity

theorem toType_nil : toType none = .nilInterface := rfl

theorem toType_descriptor (identity : Nat) :
    toType (some identity) = .rtype identity := rfl

theorem toType_identity (first second : Option Nat) :
    toType first = toType second ↔ first = second := by
  cases first <;> cases second <;> simp [toType]

end GoLean.Reflect.ToType

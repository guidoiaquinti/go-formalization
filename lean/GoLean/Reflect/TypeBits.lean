import Init.Omega

namespace GoLean.Reflect.TypeBits

structure Descriptor where
  kind : Nat
  size : Nat
  name : String

/-- Numeric type sizes are supplied in bytes by the runtime descriptor. -/
def typeBits (descriptor : Option Descriptor) : Except String Nat :=
  match descriptor with
  | none => .error "reflect: Bits of nil Type"
  | some t =>
    if t.kind < 2 ∨ 16 < t.kind then .error ("reflect: Bits of non-arithmetic Type " ++ t.name)
    else .ok (t.size * 8)

theorem typeBits_nil : typeBits none = .error "reflect: Bits of nil Type" := rfl

theorem typeBits_arithmetic (kind size : Nat) (name : String) (lower : 2 ≤ kind) (upper : kind ≤ 16) :
    typeBits (some ⟨kind, size, name⟩) = .ok (8 * size) := by
  simp [typeBits, Nat.not_lt_of_ge lower, Nat.not_lt_of_ge upper, Nat.mul_comm]

theorem typeBits_nonarithmetic (kind size : Nat) (name : String) (outside : kind < 2 ∨ 16 < kind) :
    typeBits (some ⟨kind, size, name⟩) = .error ("reflect: Bits of non-arithmetic Type " ++ name) := by
  simp [typeBits, outside]

end GoLean.Reflect.TypeBits

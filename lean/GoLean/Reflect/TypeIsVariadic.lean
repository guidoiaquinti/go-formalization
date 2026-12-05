import Init.Omega

namespace GoLean.Reflect.TypeIsVariadic

inductive Descriptor where
  | nonFunc (name : String)
  | func (outCount : Nat)

/-- The runtime function descriptor stores the variadic flag in bit 15
of its uint16 output count. The other kinds use their display name. -/
def isVariadic (descriptor : Descriptor) : Except String Bool :=
  match descriptor with
  | .nonFunc name => .error ("reflect: IsVariadic of non-func type " ++ name)
  | .func outCount => .ok (outCount / 32768 % 2 == 1)

theorem isVariadic_nonFunc (name : String) :
    isVariadic (.nonFunc name) = .error ("reflect: IsVariadic of non-func type " ++ name) := rfl

theorem isVariadic_fixed (outputs : Nat) (fits : outputs < 32768) :
    isVariadic (.func outputs) = .ok false := by
  have quotient : outputs / 32768 = 0 := by omega
  simp [isVariadic, quotient]

theorem isVariadic_variadic (outputs : Nat) (fits : outputs < 32768) :
    isVariadic (.func (32768 + outputs)) = .ok true := by
  have quotient : (32768 + outputs) / 32768 = 1 := by omega
  simp [isVariadic, quotient]

end GoLean.Reflect.TypeIsVariadic

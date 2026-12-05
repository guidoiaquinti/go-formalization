import GoLean.Reflect.TypeIsVariadic

namespace GoLean.Reflect.TypeNumOut

open GoLean.Reflect.TypeIsVariadic (Descriptor)

/-- Go 1.27.0, src/reflect/type.go:836–842 and src/internal/abi/type.go:534–536.
The high bit of the ABI output count denotes the variadic flag. -/
def typeNumOut : Descriptor → Except String Nat
  | .func packed => .ok (packed &&& (2 ^ 15 - 1))
  | .nonFunc name => .error ("reflect: NumOut of non-func type " ++ name)

theorem typeNumOut_mask (packed : Nat) :
    typeNumOut (.func packed) = .ok (packed % 32768) := by
  change Except.ok (packed &&& (2 ^ 15 - 1)) = Except.ok (packed % 2 ^ 15)
  rw [Nat.and_two_pow_sub_one_eq_mod]

theorem typeNumOut_variadic_independent (outputs : Nat) (fits : outputs < 32768)
    (variadic : Bool) :
    typeNumOut (.func (outputs + if variadic then 32768 else 0)) = .ok outputs := by
  rw [typeNumOut_mask]
  cases variadic <;> simp [Nat.mod_eq_of_lt fits]

theorem typeNumOut_nonfunction (name : String) :
    typeNumOut (.nonFunc name) = .error ("reflect: NumOut of non-func type " ++ name) := rfl

end GoLean.Reflect.TypeNumOut

import GoLean.Runtime.ErrorFormat

namespace GoLean.Runtime.PrintUint

open GoLean.Runtime.ErrorFormat (itoa)

/-- Observable bytes emitted by runtime.printuint for a uint64 input. -/
def printuint (value : Nat) : String := (itoa 20 value).2

theorem printuint_suffix (value : Nat) : printuint value = (itoa 20 value).2 := rfl

theorem printuint_small (value : Nat) (single : value < 10) :
    printuint value = String.singleton (Char.ofNat (48 + value)) := by
  change (if value < 10 then String.singleton (Char.ofNat (48 + value % 10)) ++ "" else _) = _
  simp [single, Nat.mod_eq_of_lt single]

theorem printuint_maximum : printuint 18446744073709551615 = "18446744073709551615" := by
  decide

end GoLean.Runtime.PrintUint

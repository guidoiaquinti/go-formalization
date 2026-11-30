import Init

namespace GoLean.Math.Big.NatRem

-- Project the quotient scratch to its saved stack mark. The zero divisor
-- follows Go's division-by-zero panic path after installing the restore.
def rem (u v mark : Nat) : Option Nat × Nat :=
  (if v == 0 then none else some (u % v), mark)

theorem rem_restores (u v mark : Nat) : (rem u v mark).2 = mark := rfl

theorem rem_zeroDivisor (u mark : Nat) : rem u 0 mark = (none, mark) := rfl

end GoLean.Math.Big.NatRem

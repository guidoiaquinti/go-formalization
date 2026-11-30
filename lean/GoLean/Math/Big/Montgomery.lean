import Init

namespace GoLean.Math.Big.Montgomery

private def accumulate (radix x m k : Nat) : Nat → Nat → Nat → Nat
  | 0, _, pending => pending
  | words + 1, y, pending =>
    let windowProduct := pending + x * (y % radix)
    let factor := windowProduct * k % radix
    accumulate radix x m k words (y / radix) ((windowProduct + m * factor) / radix)

/-- The pending integer includes the intermediate carry above the word window. -/
def montgomery (wordBits words x y m k : Nat) : Nat :=
  let radix := 2 ^ wordBits
  let limit := radix ^ words
  let pending := accumulate radix x m k words y 0
  if pending >= limit then (pending - m) % limit else pending

theorem montgomery_empty (wordBits : Nat) : montgomery wordBits 0 0 0 0 0 = 0 := by
  simp [montgomery, accumulate]

theorem montgomery_unreduced : montgomery 4 1 5 6 7 9 = 8 := by decide

theorem montgomery_topCarry : montgomery 4 1 14 14 15 1 = 1 := by decide

end GoLean.Math.Big.Montgomery

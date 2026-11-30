namespace GoLean.Internal.Strconv

/-- Go 1.27.0 internal/strconv/uscale.go:16–22.
The results fit every integer type admitted by the generic constraint. -/
def bool2 (value : Bool) : Nat := if value then 1 else 0

theorem bool2_zero_iff (value : Bool) : bool2 value = 0 ↔ value = false := by
  cases value <;> decide

theorem bool2_one_iff (value : Bool) : bool2 value = 1 ↔ value = true := by
  cases value <;> decide

end GoLean.Internal.Strconv

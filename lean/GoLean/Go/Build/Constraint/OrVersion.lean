import Init.Data.Int.Order

namespace GoLean.Go.Build.Constraint

/-- Go 1.27.0 go/build/constraint/vers.go:95–100.
Signed comparison with no arithmetic, modeled on mathematical integers. -/
def orVersion (x y : Int) : Int :=
  if x < y then x else y

theorem orVersion_min (x y : Int) : orVersion x y = min x y := by
  by_cases h : x < y
  · simp [orVersion, h, Int.min_eq_left (Int.le_of_lt h)]
  · exact (ite_eq_right h).trans (Int.min_eq_right (Int.le_of_not_gt h)).symm

/-- Go 1.27.0 go/build/constraint/vers.go:85–90.
Signed comparison with no arithmetic, modeled on mathematical integers. -/
def andVersion (x y : Int) : Int :=
  if y < x then x else y

theorem andVersion_max (x y : Int) : andVersion x y = max x y := by
  by_cases h : y < x
  · simp [andVersion, h, Int.max_eq_left (Int.le_of_lt h)]
  · exact (ite_eq_right h).trans (Int.max_eq_right (Int.le_of_not_gt h)).symm

end GoLean.Go.Build.Constraint

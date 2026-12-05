namespace GoLean.Go.Types

/-- Go 1.27.0, go/types/hash.go:303–309. -/
def btoi (value : Bool) : Int :=
  if value then 1 else 0

theorem btoi_false : btoi false = 0 := rfl
theorem btoi_true : btoi true = 1 := rfl

end GoLean.Go.Types

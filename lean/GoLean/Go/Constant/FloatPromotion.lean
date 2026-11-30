import GoLean.Go.Constant.Make

namespace GoLean.Go.Constant

/-- Go 1.27.0 itof converts an integer with fresh 512-bit nearest-even precision. -/
def promoteIntToFloat (integer : Int) : FractionTerms :=
  roundedRat512 ⟨integer, 1⟩

/-- Go 1.27.0 rtof converts a rational with fresh 512-bit nearest-even precision. -/
def promoteRatToFloat (value : FractionTerms) : FractionTerms :=
  roundedRat512 value

theorem promoteIntToFloat_zero : promoteIntToFloat 0 = ⟨0, 1⟩ := rfl

theorem promoteRatToFloat_zero (denominator : Nat) :
    promoteRatToFloat ⟨0, denominator⟩ = ⟨0, 1⟩ := rfl

end GoLean.Go.Constant

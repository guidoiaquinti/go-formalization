import GoLean.Math.Big.FloatIEEE

namespace GoLean.Math.Big.IntFloat64

/-- Go 1.27.0 math/big/int.go:542–558. The exact fast path and
    the arbitrary-precision Float fallback return nearest binary64. -/
def intFloat64 (x : Int) : Nat × Int :=
  let magnitude := if x == 0 then .zero else GoLean.Math.Big.FloatState.Magnitude.finite x.natAbs 0
  GoLean.Math.Big.FloatIEEE.float64 ⟨magnitude, x<0, x.natAbs.log2+1, 0, 0⟩

theorem intFloat64_zero : intFloat64 0 = (0,0) := rfl

end GoLean.Math.Big.IntFloat64

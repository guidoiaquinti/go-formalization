import GoLean.Math.RandV2.AbsInt32
import Init.Omega

namespace GoLean.Math.Rand

/-- Go 1.27.0, src/math/rand/normal.go:23–28. Its v2 counterpart has
the same sign branch and 32-bit unsigned result. -/
def absInt32 (input : BitVec 32) : BitVec 32 :=
  GoLean.Math.RandV2.absInt32 input

theorem absInt32_magnitude (input : BitVec 32) :
    (absInt32 input).toNat = input.toInt.natAbs := by
  change input.abs.toNat = input.toInt.natAbs
  rw [BitVec.toNat_abs, BitVec.toInt_eq_msb_cond]
  cases input.msb <;> simp
  have bounded := input.isLt
  simp at bounded
  omega

theorem absInt32_min : absInt32 (0x80000000 : BitVec 32) = 0x80000000 :=
  GoLean.Math.RandV2.absInt32_min

end GoLean.Math.Rand

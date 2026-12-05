import GoLean.Math.Inf
import GoLean.Math.IsInf
import GoLean.Math.IsNaN
import GoLean.Math.NaN

namespace GoLean.Math.Cmplx

/-- Go 1.27.0 src/math/cmplx/conj.go:8. Complex conjugation preserves the
real word and negates the imaginary word by toggling its binary64 sign. -/
def conj (x : BitVec 64 × BitVec 64) : BitVec 64 × BitVec 64 :=
  (x.1, x.2 ^^^ 0x8000000000000000)

theorem conj_real (x : BitVec 64 × BitVec 64) : (conj x).1 = x.1 := rfl

/-- The imaginary bit at index 63 is complemented. Each lower bit keeps
its input value, including all exponent and NaN payload bits. -/
theorem conj_imaginary_bit (x : BitVec 64 × BitVec 64) (i : Fin 64) :
    (conj x).2.getLsbD i.val =
      if i.val = 63 then !(x.2.getLsbD i.val) else x.2.getLsbD i.val := by
  have signBit : ∀ j : Fin 64,
      (0x8000000000000000 : BitVec 64).getLsbD j.val = decide (j.val = 63) := by decide
  unfold conj
  rw [BitVec.getLsbD_xor, signBit i]
  by_cases sign : i.val = 63 <;> simp [sign]

theorem conj_involutive (x : BitVec 64 × BitVec 64) : conj (conj x) = x := by
  rcases x with ⟨re, im⟩
  simp [conj, BitVec.xor_assoc]

/-- Go 1.27.0 src/math/cmplx/isinf.go:10–15. Either component may
be an infinity of either sign. -/
def isInf (x : BitVec 64 × BitVec 64) : Bool :=
  GoLean.Math.isInf x.1 0 || GoLean.Math.isInf x.2 0

theorem isInf_components (x : BitVec 64 × BitVec 64) :
    isInf x = true ↔
      (x.1.toNat = 0x7ff0000000000000 ∨ x.1.toNat = 0xfff0000000000000) ∨
      (x.2.toNat = 0x7ff0000000000000 ∨ x.2.toNat = 0xfff0000000000000) := by
  simp [isInf, GoLean.Math.isInf_spec]

/-- Go 1.27.0 src/math/cmplx/isnan.go:11–19. Infinity takes precedence over
NaN, even when the two encodings occur in different components. -/
def isNaN (x : BitVec 64 × BitVec 64) : Bool :=
  if isInf x then false
  else GoLean.Math.isNaN x.1 || GoLean.Math.isNaN x.2

theorem isNaN_inf (x : BitVec 64 × BitVec 64)
    (inf : GoLean.Math.isInf x.1 0 || GoLean.Math.isInf x.2 0) : isNaN x = false := by
  simp [isNaN, isInf, inf]

theorem isNaN_noInf (x : BitVec 64 × BitVec 64)
    (re : GoLean.Math.isInf x.1 0 = false) (im : GoLean.Math.isInf x.2 0 = false) :
    isNaN x = (GoLean.Math.isNaN x.1 || GoLean.Math.isNaN x.2) := by
  simp [isNaN, isInf, re, im]

/-- Go 1.27.0 src/math/cmplx/isnan.go:22–25 constructs both components
from the same scalar NaN value. -/
def nan : BitVec 64 × BitVec 64 :=
  (GoLean.Math.nan, GoLean.Math.nan)

theorem nan_words : nan = (0x7ff8000000000001, 0x7ff8000000000001) := rfl

theorem nan_classification : isNaN nan = true ∧ isInf nan = false := by
  decide

/-- Go 1.27.0 src/math/cmplx/isinf.go:18–21 constructs both components
from scalar positive infinity. -/
def inf : BitVec 64 × BitVec 64 :=
  (GoLean.Math.inf 1, GoLean.Math.inf 1)

theorem inf_words : inf = (0x7ff0000000000000, 0x7ff0000000000000) := rfl

theorem inf_classification : isInf inf = true ∧ isNaN inf = false := by
  decide

end GoLean.Math.Cmplx

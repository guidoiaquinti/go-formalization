import GoLean.Math.Hypot
import GoLean.Math.Atan2

namespace GoLean.Math.Cmplx

/-- Go 1.27.0 src/math/cmplx/abs.go:13. Magnitude passes the real and
imaginary words to the scalar Hypot implementation. -/
def abs (fused : Bool) (x : BitVec 64 × BitVec 64) : Option Nat :=
  GoLean.Math.hypotWords fused x.1 x.2

theorem abs_components (fused : Bool) (re im : BitVec 64) :
    abs fused (re, im) = GoLean.Math.hypotWords fused re im :=
  rfl

theorem abs_swap (fused : Bool) (re im : BitVec 64) :
    abs fused (re, im) = abs fused (im, re) :=
  GoLean.Math.hypotWords_symm fused re im

theorem abs_zeros (fused : Bool) (re im : BitVec 64)
    (reZero : re.toNat % 2^63 = 0) (imZero : im.toNat % 2^63 = 0) :
    abs fused (re, im) = some 0 :=
  GoLean.Math.hypotWords_zeros fused re im reZero imZero

/-- Go 1.27.0 src/math/cmplx/phase.go:11. Phase passes imaginary as the
y operand and real as the x operand to Atan2. -/
def phase (fused : Bool) (x : BitVec 64 × BitVec 64) : Option Nat :=
  GoLean.Math.atan2Word fused x.2 x.1

theorem phase_components (fused : Bool) (re im : BitVec 64) :
    phase fused (re, im) = GoLean.Math.atan2Word fused im re :=
  rfl

theorem phase_realAxis (fused : Bool) (re im : BitVec 64)
    (zero : im.toNat % 2^63 = 0) (notNaN : re.toNat % 2^63 ≤ 0x7ff0000000000000) :
    phase fused (re, im) =
      some (let angle := if 2^63 ≤ re.toNat then 0x400921fb54442d18 else 0
            if 2^63 ≤ im.toNat then GoLean.Math.negateWord angle else angle) :=
  GoLean.Math.atan2Word_zeroY fused im re zero notNaN

theorem phase_nan (fused : Bool) (re im : BitVec 64)
    (nan : 0x7ff0000000000000 < im.toNat % 2^63 ∨
      0x7ff0000000000000 < re.toNat % 2^63) :
    phase fused (re, im) = none :=
  GoLean.Math.atan2Word_nan fused im re nan

/-- Go 1.27.0 src/math/cmplx/polar.go:10–12 returns Abs followed by Phase. -/
def polar (hypotFused atanFused : Bool) (x : BitVec 64 × BitVec 64) :
    Option Nat × Option Nat :=
  (abs hypotFused x, phase atanFused x)

theorem polar_components (hypotFused atanFused : Bool) (x : BitVec 64 × BitVec 64) :
    polar hypotFused atanFused x =
      (GoLean.Math.hypotWords hypotFused x.1 x.2, GoLean.Math.atan2Word atanFused x.2 x.1) :=
  rfl

theorem polar_zeros (hypotFused atanFused : Bool) (re im : BitVec 64)
    (reZero : re.toNat % 2^63 = 0) (imZero : im.toNat % 2^63 = 0) :
    (polar hypotFused atanFused (re, im)).1 = some 0 :=
  abs_zeros hypotFused re im reZero imZero

end GoLean.Math.Cmplx

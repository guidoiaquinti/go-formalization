import GoLean.Math.Cmplx.AbsPhase
import GoLean.Math.Cmplx.Words
import GoLean.Math.Log

namespace GoLean.Math.Cmplx

/-- Go 1.27.0 src/math/cmplx/log.go:57–59. The real part is scalar Log
applied to the rounded magnitude. The imaginary part is Phase. -/
def log (arm64 atanFused : Bool) (x : BitVec 64 × BitVec 64) : ComplexWords :=
  let (radius, angle) := polar arm64 atanFused x
  (radius.bind (GoLean.Math.logWord arm64 ∘ BitVec.ofNat 64), angle)

theorem log_components (arm64 atanFused : Bool) (x : BitVec 64 × BitVec 64) :
    log arm64 atanFused x =
      ((abs arm64 x).bind (GoLean.Math.logWord arm64 ∘ BitVec.ofNat 64),
       phase atanFused x) := rfl

theorem log_phase (arm64 atanFused : Bool) (x : BitVec 64 × BitVec 64) :
    (log arm64 atanFused x).2 = phase atanFused x := rfl

theorem log_zeros (arm64 atanFused : Bool) (re im : BitVec 64)
    (reZero : re.toNat % 2^63 = 0) (imZero : im.toNat % 2^63 = 0) :
    (log arm64 atanFused (re, im)).1 = some 0xfff0000000000000 := by
  simp [log, polar, abs_zeros arm64 re im reZero imZero, GoLean.Math.logWord_zero]

private def log10e : Nat := 0x3fdbcb7b1526e50e

/-- Go 1.27.0 src/math/cmplx/log.go:62–65, scaling each part of Log
separately by the rounded binary64 Log10E constant. -/
def log10 (arm64 atanFused : Bool) (x : BitVec 64 × BitVec 64) : ComplexWords :=
  let (re, im) := log arm64 atanFused x
  (re.bind (multiplyWordsIEEE log10e), im.bind (multiplyWordsIEEE log10e))

theorem log10_components (arm64 atanFused : Bool) (x : BitVec 64 × BitVec 64) :
    log10 arm64 atanFused x =
      ((log arm64 atanFused x).1.bind (multiplyWordsIEEE 0x3fdbcb7b1526e50e),
       (log arm64 atanFused x).2.bind (multiplyWordsIEEE 0x3fdbcb7b1526e50e)) := rfl

theorem log10_zeros (arm64 atanFused : Bool) (re im : BitVec 64)
    (reZero : re.toNat % 2^63 = 0) (imZero : im.toNat % 2^63 = 0) :
    (log10 arm64 atanFused (re, im)).1 = some 0xfff0000000000000 := by
  simp [log10, log_zeros arm64 atanFused re im reZero imZero]
  rfl

end GoLean.Math.Cmplx

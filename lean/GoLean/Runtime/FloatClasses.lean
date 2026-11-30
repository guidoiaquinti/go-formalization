import GoLean.Math.IsNaN

namespace GoLean.Runtime.FloatClasses

/-- runtime/float.go:18 uses the same unequal-to-self operation as math.IsNaN. -/
def isNaN (word : BitVec 64) : Bool := GoLean.Math.isNaN word

/-- Only the classification of x - x is needed. Finite operands subtract to
    zero; infinity and NaN subtract to a NaN represented by a canonical encoding. -/
private def subtractSelf (word : BitVec 64) : BitVec 64 :=
  if word.toNat % 2^63 < 0x7ff0000000000000 then 0 else 0x7ff8000000000000

/-- runtime/float.go:24 inspects the result of self-subtraction. -/
def isFinite (word : BitVec 64) : Bool := !isNaN (subtractSelf word)

/-- runtime/float.go:29 first excludes NaN and then excludes finite values. -/
def isInf (word : BitVec 64) : Bool := !isNaN word && !isFinite word

theorem isNaN_spec (word : BitVec 64) :
    isNaN word = true ↔
      (0x7ff0000000000000 < word.toNat ∧ word.toNat < 0x8000000000000000) ∨
        0xfff0000000000000 < word.toNat :=
  GoLean.Math.isNaN_spec word

theorem isFinite_spec (word : BitVec 64) :
    isFinite word = true ↔ word.toNat % 2^63 < 0x7ff0000000000000 := by
  by_cases regular : word.toNat % 2^63 < 0x7ff0000000000000
  · simp [isFinite, subtractSelf, regular]
    decide
  · simp [isFinite, subtractSelf, regular]
    decide

theorem isInf_spec (word : BitVec 64) :
    isInf word = true ↔ word.toNat = 0x7ff0000000000000 ∨ word.toNat = 0xfff0000000000000 := by
  have upper := word.isLt
  simp [isInf, Bool.and_eq_true, Bool.eq_false_iff, isFinite_spec, isNaN_spec]
  omega

end GoLean.Runtime.FloatClasses

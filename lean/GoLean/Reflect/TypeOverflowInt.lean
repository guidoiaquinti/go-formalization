import Init.Data.BitVec.Lemmas
import Init.Omega

namespace GoLean.Reflect.TypeOverflowInt

inductive Width where
  | bits8 | bits16 | bits32 | bits64

def Width.bits : Width → Nat
  | .bits8 => 8
  | .bits16 => 16
  | .bits32 => 32
  | .bits64 => 64

inductive Descriptor where
  | signed (width : Width)
  | other (name : String)

private def truncate (width : Width) (word : BitVec 64) : BitVec 64 :=
  let shift := 64 - width.bits
  (word <<< shift).sshiftRight shift

/-- Go 1.27.0, src/reflect/type.go:882–891. The descriptor supplies
a signed integer size, so the two shifts discard and re-extend high bits. -/
def typeOverflowInt (descriptor : Descriptor) (word : BitVec 64) : Except String Bool :=
  match descriptor with
  | .signed width => .ok (word != truncate width word)
  | .other name => .error ("reflect: OverflowInt of non-int type " ++ name)

private theorem truncate_signed (width : Width) (word : BitVec 64) :
    truncate width word = (word.setWidth width.bits).signExtend 64 := by
  have positive : 0 < width.bits := by cases width <;> decide
  have bounded : width.bits ≤ 64 := by cases width <;> decide
  apply BitVec.eq_of_getLsbD_eq_iff.mpr
  intro i hi
  rw [truncate, BitVec.getLsbD_sshiftRight, BitVec.getLsbD_signExtend]
  by_cases within : i < width.bits
  · have inrange : 64 - width.bits + i < 64 := by omega
    have pastShift : ¬ 64 - width.bits + i < 64 - width.bits := by omega
    have cancel : 64 - width.bits + i - (64 - width.bits) = i := by omega
    simp [Nat.not_le.mpr hi, hi, within, inrange, pastShift, cancel]
  · have out : ¬ 64 - width.bits + i < 64 := by omega
    have pastShift : ¬ 63 < 64 - width.bits := by omega
    have signIndex : 63 - (64 - width.bits) = width.bits - 1 := by omega
    have finalBit : width.bits - 1 < width.bits := by omega
    simp [Nat.not_le.mpr hi, hi, within, out, BitVec.msb_eq_getLsbD_last,
      pastShift, signIndex, finalBit]
    simp [← BitVec.getLsbD_eq_getElem]

private theorem toInt_truncate (width : Width) (word : BitVec 64) :
    (truncate width word).toInt = (BitVec.ofInt width.bits word.toInt).toInt := by
  have bounded : width.bits ≤ 64 := by cases width <;> decide
  rw [truncate_signed, BitVec.toInt_signExtend_of_le bounded,
    ← BitVec.signExtend_eq_setWidth_of_le word bounded, BitVec.toInt_signExtend_eq_toInt_bmod_of_le word bounded]
  exact (BitVec.toInt_ofInt _).symm

theorem typeOverflowInt_range (width : Width) (word : BitVec 64) :
    typeOverflowInt (.signed width) word = .ok false ↔
      -2 ^ (width.bits - 1) ≤ word.toInt ∧ word.toInt < 2 ^ (width.bits - 1) := by
  have positive : 0 < width.bits := by cases width <;> decide
  have convert := toInt_truncate width word
  constructor
  · intro fit
    have same : word = truncate width word := by simpa [typeOverflowInt] using fit
    have eqInt : word.toInt = (truncate width word).toInt := congrArg BitVec.toInt same
    rw [eqInt, convert]
    exact ⟨BitVec.le_toInt _, BitVec.toInt_lt⟩
  · rintro ⟨lower, upper⟩
    have sameInt : (truncate width word).toInt = word.toInt :=
      convert.trans (BitVec.toInt_ofInt_eq_self positive lower upper)
    have same : word = truncate width word := by
      simpa using congrArg (BitVec.ofInt 64) sameInt.symm
    change Except.ok (word != truncate width word) = Except.ok false
    rw [← same]
    simp

/-- The signed interval for each genuine descriptor width.
The specification does not depend on the modeled size accessor. -/
theorem typeOverflowInt_descriptor_range (width : Width) (word : BitVec 64) :
    typeOverflowInt (.signed width) word = .ok false ↔
      match width with
      | .bits8 => -2 ^ 7 ≤ word.toInt ∧ word.toInt < 2 ^ 7
      | .bits16 => -2 ^ 15 ≤ word.toInt ∧ word.toInt < 2 ^ 15
      | .bits32 => -2 ^ 31 ≤ word.toInt ∧ word.toInt < 2 ^ 31
      | .bits64 => -2 ^ 63 ≤ word.toInt ∧ word.toInt < 2 ^ 63 := by
  cases width with
  | bits8 => exact typeOverflowInt_range .bits8 word
  | bits16 => exact typeOverflowInt_range .bits16 word
  | bits32 => exact typeOverflowInt_range .bits32 word
  | bits64 => exact typeOverflowInt_range .bits64 word

theorem typeOverflowInt_rejects (name : String) (word : BitVec 64) :
    typeOverflowInt (.other name) word = .error ("reflect: OverflowInt of non-int type " ++ name) := rfl

end GoLean.Reflect.TypeOverflowInt

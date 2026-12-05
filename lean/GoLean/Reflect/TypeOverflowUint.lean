import GoLean.Reflect.TypeOverflowInt

namespace GoLean.Reflect.TypeOverflowUint

open GoLean.Reflect.TypeOverflowInt (Width)

inductive Descriptor where
  | unsigned (width : Width)
  | other (name : String)

private def truncate (width : Width) (word : BitVec 64) : BitVec 64 :=
  let shift := 64 - width.bits
  (word <<< shift) >>> shift

/-- Go 1.27.0, src/reflect/type.go:893–902. The unsigned descriptor's
width determines the two logical shifts used in the round trip. -/
def typeOverflowUint (descriptor : Descriptor) (word : BitVec 64) : Except String Bool :=
  match descriptor with
  | .unsigned width => .ok (word != truncate width word)
  | .other name => .error ("reflect: OverflowUint of non-uint type " ++ name)

private theorem truncate_unsigned (width : Width) (word : BitVec 64) :
    truncate width word = (word.setWidth width.bits).setWidth 64 := by
  have bounded : width.bits ≤ 64 := by cases width <;> decide
  apply BitVec.eq_of_getLsbD_eq_iff.mpr
  intro i hi
  rw [truncate, BitVec.getLsbD_ushiftRight, BitVec.getLsbD_shiftLeft]
  by_cases within : i < width.bits
  · have inrange : 64 - width.bits + i < 64 := by omega
    have pastShift : ¬ 64 - width.bits + i < 64 - width.bits := by omega
    have cancel : 64 - width.bits + i - (64 - width.bits) = i := by omega
    simp [hi, within, inrange, pastShift, cancel]
  · have out : ¬ 64 - width.bits + i < 64 := by omega
    simp [within, out]

private theorem truncate_mod (width : Width) (word : BitVec 64) :
    (truncate width word).toNat = word.toNat % 2 ^ width.bits := by
  have bounded : width.bits ≤ 64 := by cases width <;> decide
  rw [truncate_unsigned, BitVec.toNat_setWidth,
    Nat.mod_eq_of_lt (Nat.lt_of_lt_of_le (word.setWidth width.bits).isLt
      (Nat.pow_le_pow_right (by decide) bounded)), BitVec.toNat_setWidth]

theorem typeOverflowUint_range (width : Width) (word : BitVec 64) :
    typeOverflowUint (.unsigned width) word = .ok false ↔ word.toNat < 2 ^ width.bits := by
  constructor
  · intro fit
    have same : word = truncate width word := by simpa [typeOverflowUint] using fit
    calc
      word.toNat = (truncate width word).toNat := congrArg BitVec.toNat same
      _ = word.toNat % 2 ^ width.bits := truncate_mod width word
      _ < 2 ^ width.bits := Nat.mod_lt _ (Nat.two_pow_pos _)
  · intro bound
    have same : truncate width word = word :=
      BitVec.toNat_inj.mp ((truncate_mod width word).trans (Nat.mod_eq_of_lt bound))
    simp [typeOverflowUint, same]

/-- The unsigned upper bound for each genuine descriptor width,
specified independently of the modeled size accessor. -/
theorem typeOverflowUint_descriptor_range (width : Width) (word : BitVec 64) :
    typeOverflowUint (.unsigned width) word = .ok false ↔
      match width with
      | .bits8 => word.toNat < 2 ^ 8
      | .bits16 => word.toNat < 2 ^ 16
      | .bits32 => word.toNat < 2 ^ 32
      | .bits64 => word.toNat < 2 ^ 64 := by
  cases width with
  | bits8 => exact typeOverflowUint_range .bits8 word
  | bits16 => exact typeOverflowUint_range .bits16 word
  | bits32 => exact typeOverflowUint_range .bits32 word
  | bits64 => exact typeOverflowUint_range .bits64 word

theorem typeOverflowUint_rejects (name : String) (word : BitVec 64) :
    typeOverflowUint (.other name) word = .error ("reflect: OverflowUint of non-uint type " ++ name) := rfl

end GoLean.Reflect.TypeOverflowUint

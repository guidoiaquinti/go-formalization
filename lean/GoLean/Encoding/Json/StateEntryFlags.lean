import Init.Data.BitVec.Lemmas

namespace GoLean.Encoding.Json.StateEntryFlags

/-- Go 1.27.0 encoding/json/jsontext/state.go:434–447 and 468–470. -/
def isArray (entry : BitVec 64) : Bool :=
  entry &&& 0x8000000000000000 == 0

/-- Go 1.27.0 encoding/json/jsontext/state.go:518–520. -/
def isActiveNamespace (entry : BitVec 64) : Bool :=
  entry &&& 0x4000000000000000 == 0

/-- Go 1.27.0 encoding/json/jsontext/state.go:528–530. -/
def isValidNamespace (entry : BitVec 64) : Bool :=
  entry &&& 0x2000000000000000 == 0

/-- Go 1.27.0 encoding/json/jsontext/state.go:458–460. -/
def entryLength (entry : BitVec 64) : Nat :=
  (entry &&& 0x1fffffffffffffff).toNat

/-- Go 1.27.0 encoding/json/jsontext/state.go:463–465. -/
def isObject (entry : BitVec 64) : Bool :=
  entry &&& 0x8000000000000000 == 0x8000000000000000

/-- Go 1.27.0 encoding/json/jsontext/state.go:474–476. -/
def needObjectName (entry : BitVec 64) : Bool :=
  entry &&& 0x8000000000000001 == 0x8000000000000000

/-- Go 1.27.0 encoding/json/jsontext/state.go:486–488. -/
def needObjectValue (entry : BitVec 64) : Bool :=
  entry &&& 0x8000000000000001 == 0x8000000000000001

/-- Go 1.27.0 encoding/json/jsontext/state.go:480–482. -/
def needImplicitColon (entry : BitVec 64) : Bool := needObjectValue entry

/-- Go 1.27.0 encoding/json/jsontext/state.go:493–495. -/
def needImplicitComma (entry : BitVec 64) (next : BitVec 8) : Bool :=
  !needObjectValue entry && 0 < entryLength entry && next != 125 && next != 93

/-- Go 1.27.0 encoding/json/jsontext/state.go:500–502. -/
def increment (entry : BitVec 64) : BitVec 64 := entry + 1

/-- Go 1.27.0 encoding/json/jsontext/state.go:506–508. -/
def decrement (entry : BitVec 64) : BitVec 64 := entry - 1

/-- Go 1.27.0 encoding/json/jsontext/state.go:512–514. -/
def disableNamespace (entry : BitVec 64) : BitVec 64 := entry ||| 0x4000000000000000

/-- Go 1.27.0 encoding/json/jsontext/state.go:523–525. -/
def invalidateNamespace (entry : BitVec 64) : BitVec 64 := entry ||| 0x2000000000000000

private theorem maskBit (bit i : Nat) (inRange : i < 64) :
    (((1 : BitVec 64) <<< bit).getLsbD i) = decide (i = bit) := by
  by_cases same : i = bit
  · subst i
    simp [inRange]
  · by_cases lower : i < bit
    · simp [lower, same]
    · have sub : i - bit ≠ 0 := by omega
      simp [lower, same, sub]

private theorem clearBit (entry : BitVec 64) (bit : Nat) (inRange : bit < 64) :
    (entry &&& ((1 : BitVec 64) <<< bit) == 0) = !entry.getLsbD bit := by
  have test : (entry &&& ((1 : BitVec 64) <<< bit) = 0) ↔ entry.getLsbD bit = false := by
    constructor
    · intro zero
      have seen := congrArg (fun word : BitVec 64 => word.getLsbD bit) zero
      change (entry &&& ((1 : BitVec 64) <<< bit)).getLsbD bit = (0 : BitVec 64).getLsbD bit at seen
      rw [BitVec.getLsbD_and, maskBit bit bit inRange] at seen
      simpa using seen
    · intro clear
      apply BitVec.eq_of_getLsbD_eq
      intro i hi
      rw [BitVec.getLsbD_and, maskBit bit i hi]
      by_cases same : i = bit
      · subst i
        simp [clear]
      · simp [same]
  cases value : entry.getLsbD bit
  · exact beq_iff_eq.mpr (test.mpr value)
  · apply Bool.eq_false_iff.mpr
    intro hit
    have clear := test.mp (beq_iff_eq.mp hit)
    simp [value] at clear

theorem isArray_bit (entry : BitVec 64) : isArray entry = !entry.getLsbD 63 :=
  clearBit entry 63 (by decide)

theorem isActiveNamespace_bit (entry : BitVec 64) :
    isActiveNamespace entry = !entry.getLsbD 62 :=
  clearBit entry 62 (by decide)

theorem isValidNamespace_bit (entry : BitVec 64) :
    isValidNamespace entry = !entry.getLsbD 61 :=
  clearBit entry 61 (by decide)

private theorem keepBit (entry : BitVec 64) (bit : Nat) :
    entry &&& ((1 : BitVec 64) <<< bit) =
      if entry.getLsbD bit then (1 : BitVec 64) <<< bit else 0 := by
  apply BitVec.eq_of_getLsbD_eq
  intro i hi
  rw [BitVec.getLsbD_and, maskBit bit i hi]
  split
  · rw [maskBit bit i hi]
    by_cases same : i = bit
    · subst i
      simp_all
    · simp [same]
  · by_cases same : i = bit
    · subst i
      simp_all
    · simp [same]

theorem entryLength_count (entry : BitVec 64) : entryLength entry = entry.toNat % 2^61 := by
  unfold entryLength
  rw [BitVec.toNat_and]
  exact Nat.and_two_pow_sub_one_eq_mod entry.toNat 61

theorem isObject_bit (entry : BitVec 64) : isObject entry = entry.getLsbD 63 := by
  unfold isObject
  change (entry &&& ((1 : BitVec 64) <<< 63) == _) = _
  rw [keepBit]
  cases entry.getLsbD 63 <;> rfl

private theorem keepObjectAndParity (entry : BitVec 64) :
    entry &&& 0x8000000000000001 =
      (if entry.getLsbD 63 then 0x8000000000000000 else 0) |||
      (if entry.getLsbD 0 then 1 else 0) := by
  change entry &&& (((1 : BitVec 64) <<< 63) ||| ((1 : BitVec 64) <<< 0)) = _
  rw [BitVec.and_or_distrib_left, keepBit, keepBit]
  rfl

theorem needObjectName_bits (entry : BitVec 64) :
    needObjectName entry = (entry.getLsbD 63 && !entry.getLsbD 0) := by
  unfold needObjectName
  rw [keepObjectAndParity]
  cases entry.getLsbD 63 <;> cases entry.getLsbD 0 <;> rfl

theorem needObjectValue_bits (entry : BitVec 64) :
    needObjectValue entry = (entry.getLsbD 63 && entry.getLsbD 0) := by
  unfold needObjectValue
  rw [keepObjectAndParity]
  cases entry.getLsbD 63 <;> cases entry.getLsbD 0 <;> rfl

theorem needImplicitColon_bits (entry : BitVec 64) :
    needImplicitColon entry = (entry.getLsbD 63 && entry.getLsbD 0) :=
  needObjectValue_bits entry

theorem needImplicitComma_bits (entry : BitVec 64) (next : BitVec 8) :
    needImplicitComma entry next =
      (!(entry.getLsbD 63 && entry.getLsbD 0) &&
        entry.toNat % 2^61 != 0 && next != 125 && next != 93) := by
  rw [needImplicitComma, needObjectValue_bits, entryLength_count]
  have nonempty : (decide (0 < entry.toNat % 2^61)) = (entry.toNat % 2^61 != 0) := by
    by_cases zero : entry.toNat % 2^61 = 0
    · simp [zero]
    · have positive : 0 < entry.toNat % 2^61 := Nat.pos_of_ne_zero zero
      rw [show decide (0 < entry.toNat % 2^61) = true from decide_eq_true positive]
      exact (bne_iff_ne.mpr zero).symm
  rw [nonempty]

theorem increment_wrap : increment (0xffffffffffffffff : BitVec 64) = 0 := rfl

theorem decrement_wrap : decrement (0 : BitVec 64) = 0xffffffffffffffff := rfl

theorem disableNamespace_bits (entry : BitVec 64) (i : Nat) (within : i < 64) :
    (disableNamespace entry).getLsbD i = (entry.getLsbD i || decide (i = 62)) := by
  change (entry ||| ((1 : BitVec 64) <<< 62)).getLsbD i = _
  rw [BitVec.getLsbD_or, maskBit 62 i within]

theorem invalidateNamespace_bits (entry : BitVec 64) (i : Nat) (within : i < 64) :
    (invalidateNamespace entry).getLsbD i = (entry.getLsbD i || decide (i = 61)) := by
  change (entry ||| ((1 : BitVec 64) <<< 61)).getLsbD i = _
  rw [BitVec.getLsbD_or, maskBit 61 i within]

end GoLean.Encoding.Json.StateEntryFlags

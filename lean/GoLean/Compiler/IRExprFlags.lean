import Init.Data.BitVec.Lemmas

namespace GoLean.Compiler.IRExprFlags

def exprFlag (word : BitVec 8) (bit : Nat) : Bool :=
  word &&& ((1 : BitVec 8) <<< bit) != 0

def setExprFlag (word : BitVec 8) (bit : Nat) (value : Bool) : BitVec 8 :=
  let mask := (1 : BitVec 8) <<< bit
  if value then word ||| mask else word &&& ~~~ mask

def markExprNonNil (word : BitVec 8) : BitVec 8 :=
  word ||| 1

private theorem mask_bit (bit i : Nat) (inRange : i < 8) :
    (((1 : BitVec 8) <<< bit).getLsbD i) = decide (i = bit) := by
  by_cases same : i = bit
  · subst i
    simp [inRange]
  · by_cases lower : i < bit
    · simp [lower, same]
    · have sub : i - bit ≠ 0 := by omega
      simp [lower, same, sub]

theorem exprFlag_value (word : BitVec 8) (bit : Nat) (inRange : bit < 8) :
    exprFlag word bit = word.getLsbD bit := by
  unfold exprFlag
  have mask : word &&& ((1 : BitVec 8) <<< bit) =
      if word.getLsbD bit then (1 : BitVec 8) <<< bit else 0 := by
    apply BitVec.eq_of_getLsbD_eq
    intro i hi
    rw [BitVec.getLsbD_and, mask_bit bit i hi]
    split
    · rw [mask_bit bit i hi]
      by_cases same : i = bit
      · subst i
        simp_all
      · simp [same]
    · by_cases same : i = bit
      · subst i
        simp_all
      · simp [same]
  rw [mask]
  cases h : word.getLsbD bit
  · rfl
  · have nonzero : ((1 : BitVec 8) <<< bit) ≠ 0 := by
      intro zero
      have hit := mask_bit bit bit inRange
      rw [zero] at hit
      simp at hit
    change (((1 : BitVec 8) <<< bit) != 0) = true
    exact bne_iff_ne.mpr nonzero

theorem setExprFlag_bit (word : BitVec 8) (bit i : Nat) (value : Bool)
    (inRange : i < 8) :
    (setExprFlag word bit value).getLsbD i =
      if i = bit then value else word.getLsbD i := by
  cases value
  · simp only [setExprFlag, Bool.false_eq_true, ite_false, BitVec.getLsbD_and,
      BitVec.getLsbD_not, mask_bit bit i inRange]
    by_cases same : i = bit <;> simp [inRange, same]
  · simp only [setExprFlag, ite_true, BitVec.getLsbD_or, mask_bit bit i inRange]
    by_cases same : i = bit <;> simp [same]

theorem markExprNonNil_bit (word : BitVec 8) (i : Nat) (inRange : i < 8) :
    (markExprNonNil word).getLsbD i = if i = 0 then true else word.getLsbD i := by
  simpa [markExprNonNil, setExprFlag] using setExprFlag_bit word 0 i true inRange

end GoLean.Compiler.IRExprFlags

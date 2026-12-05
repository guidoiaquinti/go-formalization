import GoLean.Runtime.Alignment

namespace GoLean.Go.Types.Align

/-- Go 1.27.0, go/types/sizes.go:337–343. The assertion is checked
before the signed result of the fixed-width mask operation is read. -/
def align (x a : BitVec 64) : Option Int :=
  if 0 ≤ x.toInt ∧ 1 ≤ a.toInt ∧ a.toInt ≤ 8 ∧ a &&& (a - 1) = 0 then
    some (GoLean.Runtime.alignUp x a).toInt
  else none

private theorem validAlignment (a : BitVec 64) :
    (1 ≤ a.toInt ∧ a.toInt ≤ 8 ∧ a &&& (a - 1) = 0) ↔
      a = 1 ∨ a = 2 ∨ a = 4 ∨ a = 8 := by
  constructor
  · intro ⟨lower, upper, bits⟩
    have table : ∀ i : Fin 9,
        let a := BitVec.ofNat 64 i.val
        1 ≤ a.toInt ∧ a.toInt ≤ 8 ∧ a &&& (a - 1) = 0 →
          a = 1 ∨ a = 2 ∨ a = 4 ∨ a = 8 := by decide
    have bound : a.toInt.toNat < 9 := by omega
    have word : BitVec.ofNat 64 a.toInt.toNat = a := by
      rw [← BitVec.ofInt_natCast, Int.toNat_of_nonneg (by omega), BitVec.ofInt_toInt]
    have accepted := table ⟨a.toInt.toNat, bound⟩
    rw [word] at accepted
    exact accepted ⟨lower, upper, bits⟩
  · rintro (rfl | rfl | rfl | rfl) <;> decide

theorem align_rejected (x a : BitVec 64) (bad : x.toInt < 0 ∨
    ¬ (a = 1 ∨ a = 2 ∨ a = 4 ∨ a = 8)) : align x a = none := by
  rcases bad with negative | invalid
  · simp [align, Int.not_le.mpr negative]
  · unfold align
    apply ite_eq_right
    intro accepted
    exact invalid ((validAlignment a).mp accepted.2)

private theorem clearLowBits (word : BitVec 64) (bits : Nat) :
    word &&& ~~~(BitVec.ofNat 64 (2 ^ bits - 1)) =
      BitVec.ofNat 64 (word.toNat / 2 ^ bits * 2 ^ bits) := by
  apply BitVec.eq_of_getLsbD_eq
  intro index inside
  rw [BitVec.getLsbD_and, BitVec.getLsbD_not, BitVec.getLsbD_ofNat, BitVec.getLsbD_ofNat,
    Nat.testBit_two_pow_sub_one, Nat.testBit_mul_two_pow, Nat.testBit_div_two_pow]
  by_cases low : index < bits
  · simp [inside, low, Nat.not_le.mpr low]
  · have high : bits ≤ index := Nat.le_of_not_gt low
    have sum : index - bits + bits = index := by omega
    simp [inside, low, high, sum, BitVec.getLsbD]

private theorem alignmentMask (bits : Nat) (small : bits < 4) :
    (BitVec.ofNat 64 (2 ^ bits)) - 1 = BitVec.ofNat 64 (2 ^ bits - 1) := by
  have cases : bits = 0 ∨ bits = 1 ∨ bits = 2 ∨ bits = 3 := by omega
  rcases cases with (rfl | rfl | rfl | rfl) <;> decide

private theorem alignmentAccepted (bits : Nat) (small : bits < 4) :
    let a := BitVec.ofNat 64 (2 ^ bits)
    1 ≤ a.toInt ∧ a.toInt ≤ 8 ∧ a &&& (a - 1) = 0 := by
  have cases : bits = 0 ∨ bits = 1 ∨ bits = 2 ∨ bits = 3 := by omega
  rcases cases with (rfl | rfl | rfl | rfl) <;> decide

/-- Rounding uses ordinary nonnegative integer arithmetic, then the
rounded value is read as signed int64, including positive overflow. -/
theorem align_rounded (x : BitVec 64) (nonnegative : 0 ≤ x.toInt)
    (bits : Nat) (small : bits < 4) :
    align x (BitVec.ofNat 64 (2 ^ bits)) =
      some (BitVec.ofNat 64 ((x.toNat + (2 ^ bits - 1)) / 2 ^ bits * 2 ^ bits)).toInt := by
  have inputBound : x.toNat < 2 ^ 63 := by
    have range := x.isLt
    rw [BitVec.toInt_eq_toNat_cond] at nonnegative
    split at nonnegative <;> omega
  have alignBound : 2 ^ bits ≤ 8 := by
    have cases : bits = 0 ∨ bits = 1 ∨ bits = 2 ∨ bits = 3 := by omega
    rcases cases with (rfl | rfl | rfl | rfl) <;> decide
  have maskBound : 2 ^ bits - 1 < 2 ^ 64 := by omega
  have sumBound : x.toNat + (2 ^ bits - 1) < 2 ^ 64 := by omega
  rw [align, ite_eq_left ⟨nonnegative, alignmentAccepted bits small⟩]
  unfold GoLean.Runtime.alignUp GoLean.Runtime.alignDown
  have regroup : x + BitVec.ofNat 64 (2 ^ bits) - 1 = x + (BitVec.ofNat 64 (2 ^ bits) - 1) := by
    simp only [BitVec.sub_eq_add_neg, BitVec.add_assoc]
  rw [regroup, alignmentMask bits small, clearLowBits]
  simp [Nat.mod_eq_of_lt maskBound, Nat.mod_eq_of_lt sumBound]

end GoLean.Go.Types.Align

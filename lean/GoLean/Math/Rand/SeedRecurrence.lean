import GoLean.Math.Rand.NewSource
import Init.Data.BitVec.Lemmas

namespace GoLean.Math.Rand

/-- Go 1.27.0, src/math/rand/rng.go:187–201. The native signed
32-bit word is interpreted before the truncated quotient and remainder. -/
def seedrand (input : BitVec 32) : Int :=
  seedStep input.toInt

private theorem seedIntermediates_nonnegative (x : Int)
    (lo : 0 ≤ x) (hi : x ≤ 2147483648) :
    let a := 48271 * x.tmod 44488
    let b := 3399 * x.tdiv 44488
    0 ≤ a ∧ a < 2147483647 ∧ 0 ≤ b ∧ b < 2147483647 := by
  have remLo := Int.emod_nonneg x (by decide : (44488 : Int) ≠ 0)
  have remHi := Int.emod_lt_of_pos x (by decide : (0 : Int) < 44488)
  have splitState := Int.emod_add_ediv_mul x 44488
  simp only [Int.tmod_eq_emod_of_nonneg lo, Int.tdiv_eq_ediv_of_nonneg lo]
  omega

private theorem seedIntermediates (x : Int) (lo : -2147483648 ≤ x) (hi : x ≤ 2147483647) :
    let a := 48271 * x.tmod 44488
    let b := 3399 * x.tdiv 44488
    (-2147483648 ≤ a ∧ a ≤ 2147483647) ∧
    (-2147483648 ≤ b ∧ b ≤ 2147483647) ∧
      (-2147483647 < a - b ∧ a - b < 2147483647) := by
  by_cases positive : 0 ≤ x
  · have bounds := seedIntermediates_nonnegative x positive (by omega)
    dsimp only at bounds ⊢
    omega
  · have bounds := seedIntermediates_nonnegative (-x) (by omega) (by omega)
    simp only [Int.neg_tdiv, Int.neg_tmod] at bounds
    dsimp only at bounds ⊢
    omega

theorem seedrand_modulo (input : BitVec 32) :
    seedrand input = (48271 * input.toInt) % 2147483647 := by
  let x := input.toInt
  let t := 48271 * x.tmod 44488 - 3399 * x.tdiv 44488
  have lo : -2147483648 ≤ x := BitVec.le_toInt input
  have hi : x < 2147483648 := BitVec.toInt_lt
  obtain ⟨_, _, lower, upper⟩ := seedIntermediates x lo (by omega)
  change -2147483647 < t at lower
  change t < 2147483647 at upper
  have splitState := Int.tmod_add_tdiv_mul x 44488
  have identity : 48271 * x = t + x.tdiv 44488 * 2147483647 := by
    dsimp [t]
    omega
  change (if t < 0 then t + 2147483647 else t) = (48271 * x) % 2147483647
  rw [identity, Int.add_mul_emod_self_right]
  by_cases negative : t < 0
  · rw [ite_eq_left negative]
    have same : (t + 2147483647) % 2147483647 = t % 2147483647 := by
      simp
    rw [← same, Int.emod_eq_of_lt (by omega) (by omega)]
  · rw [ite_eq_right negative, Int.emod_eq_of_lt (by omega) upper]

/-- Go 1.27.0, src/math/rand/rng.go:204–229. A nonnil receiver's
fields are overwritten regardless of previous cursor or vector contents. -/
def rngSourceSeed (old : Option SeededSource) (seed : Int) : Option SeededSource :=
  old.map fun _ => newSource seed

theorem rngSourceSeed_nil (seed : Int) : rngSourceSeed none seed = none := rfl

theorem rngSourceSeed_shape (old : SeededSource) (seed : Int) :
    (rngSourceSeed (some old) seed).map
      (fun state => (state.tap, state.feed, state.vector.length)) = some (0, 334, 607) := by
  obtain ⟨tap, feed, length⟩ := newSource_shape seed
  simp [rngSourceSeed, tap, feed, length]

theorem rngSourceSeed_word (old : SeededSource) (seed : Int) (index : Nat) :
    (rngSourceSeed (some old) seed).bind (fun state => state.vector[index]?) =
      seedTable[index]?.map (seededWord (seedAdvance (20 + 3 * index) (normalizeSeed seed))) :=
  newSource_word seed index

end GoLean.Math.Rand

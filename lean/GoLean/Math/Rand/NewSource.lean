import Init.Data.BitVec.Basic
import Init.Data.Int.DivMod
import Init.Omega
import GoLean.Math.Rand.SeedTable

namespace GoLean.Math.Rand

/-- Go's signed remainder, followed by its negative and zero corrections.
Euclidean remainder combines taking the signed remainder and adding the
positive modulus when that remainder is negative. -/
def normalizeSeed (seed : Int) : Int :=
  let reduced := seed % 2147483647
  if reduced = 0 then 89482311 else reduced

/-- The pinned Park–Miller step written with the source's quotient and
remainder to reflect its bounded intermediate arithmetic. -/
def seedStep (state : Int) : Int :=
  let test := 48271 * (state.tmod 44488) - 3399 * (state.tdiv 44488)
  if test < 0 then test + 2147483647 else test

def seedAdvance : Nat → Int → Int
  | 0, state => state
  | n + 1, state => seedAdvance n (seedStep state)

private theorem seedAdvance_add (first second : Nat) (state : Int) :
    seedAdvance (first + second) state = seedAdvance second (seedAdvance first state) := by
  induction first generalizing state with
  | zero => simp [seedAdvance]
  | succ first ih =>
    rw [show first + 1 + second = first + second + 1 by omega]
    simp only [seedAdvance, ih]

/-- Advance three times per slot, combining the low 64 bits of three
shifted states and the matching signed cooked word, in source order. -/
def seededWord (state cooked : Int) : BitVec 64 :=
  let a := seedStep state
  let b := seedStep a
  let c := seedStep b
  ((BitVec.ofInt 64 a <<< 40) ^^^ (BitVec.ofInt 64 b <<< 20) ^^^
    BitVec.ofInt 64 c ^^^ BitVec.ofInt 64 cooked)

private def seededVector (state : Int) : List Int → List (BitVec 64)
  | [] => []
  | cooked :: rest =>
    seededWord state cooked :: seededVector (seedAdvance 3 state) rest

private theorem seededVector_length (state : Int) (table : List Int) :
    (seededVector state table).length = table.length := by
  induction table generalizing state with
  | nil => rfl
  | cons word rest ih => simp [seededVector, ih]

private theorem seededVector_at (state : Int) (table : List Int) (index : Nat) :
    (seededVector state table)[index]? =
      table[index]?.map (seededWord (seedAdvance (3 * index) state)) := by
  induction table generalizing state index with
  | nil => simp [seededVector]
  | cons word rest ih =>
    cases index with
    | zero => simp [seededVector, seedAdvance]
    | succ index =>
      simp only [seededVector, List.getElem?_cons_succ, ih]
      rw [show 3 * (index + 1) = 3 + 3 * index by omega, seedAdvance_add]

structure SeededSource where
  tap : Nat
  feed : Nat
  vector : List (BitVec 64)

/-- Go 1.27.0, src/math/rand/rand.go:51–59 and rng.go:204–229.
Warm up twenty steps before the first output slot. -/
def newSource (seed : Int) : SeededSource :=
  ⟨0, 334, seededVector (seedAdvance 20 (normalizeSeed seed)) seedTable⟩

theorem normalizeSeed_range (seed : Int) :
    0 < normalizeSeed seed ∧ normalizeSeed seed < 2147483647 := by
  have lower := Int.emod_nonneg seed (by decide : (2147483647 : Int) ≠ 0)
  have upper := Int.emod_lt_of_pos seed (by decide : (0 : Int) < 2147483647)
  simp only [normalizeSeed]
  by_cases zero : seed % 2147483647 = 0 <;> simp [zero] <;> omega

theorem normalizeSeed_source (seed : Int) :
    let rem := seed.tmod 2147483647
    let positive := if rem < 0 then rem + 2147483647 else rem
    normalizeSeed seed = (if positive = 0 then 89482311 else positive) := by
  have lower := Int.emod_nonneg seed (by decide : (2147483647 : Int) ≠ 0)
  have upper := Int.emod_lt_of_pos seed (by decide : (0 : Int) < 2147483647)
  simp only [normalizeSeed, Int.tmod_eq_emod, Int.dvd_iff_emod_eq_zero]
  by_cases adjust : 0 ≤ seed ∨ seed % 2147483647 = 0 <;>
    simp only [adjust, ite_true, ite_false] <;>
    split <;> simp_all <;> omega

theorem seedStep_int32 (state : Int) (lo : 0 ≤ state) (hi : state < 2147483647) :
    let a := 48271 * state.tmod 44488
    let b := 3399 * state.tdiv 44488
    (0 ≤ a ∧ a ≤ 2147483647) ∧ (0 ≤ b ∧ b ≤ 2147483647) ∧
      (-2147483648 ≤ a - b ∧ a - b ≤ 2147483647) ∧
      (0 ≤ seedStep state ∧ seedStep state < 2147483647) := by
  have remLo := Int.emod_nonneg state (by decide : (44488 : Int) ≠ 0)
  have remHi := Int.emod_lt_of_pos state (by decide : (0 : Int) < 44488)
  have splitState := Int.emod_add_ediv_mul state 44488
  simp only [seedStep, Int.tmod_eq_emod_of_nonneg lo, Int.tdiv_eq_ediv_of_nonneg lo]
  split <;> omega

set_option maxRecDepth 16384 in
theorem newSource_shape (seed : Int) :
    (newSource seed).tap = 0 ∧ (newSource seed).feed = 334 ∧
    (newSource seed).vector.length = 607 := by
  simp only [newSource, true_and, seededVector_length]
  rfl

theorem newSource_word (seed : Int) (index : Nat) :
    (newSource seed).vector[index]? =
      seedTable[index]?.map (seededWord (seedAdvance (20 + 3 * index) (normalizeSeed seed))) := by
  simp only [newSource, seededVector_at, seedAdvance_add]

end GoLean.Math.Rand

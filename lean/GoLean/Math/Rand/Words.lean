import Init.Data.BitVec.Lemmas

namespace GoLean.Math.Rand

inductive WordCall
  | int63
  | uint64
  deriving DecidableEq

/-- Two ordered Int63 replies, and an optional Source64 capability.
An absent reply represents the callback raising. -/
structure WordSource where
  first : Option (BitVec 63)
  second : Option (BitVec 63)
  wide : Option (Option (BitVec 64))

/-- An absent source represents a nil receiver or nil Source interface.
Both panic before entering a source method. -/
abbrev WordState := Option WordSource

abbrev WordResult := Option Nat × List WordCall

private def pull (src : WordState) (convert : BitVec 63 → Nat) : WordResult :=
  match src with
  | none => (none, [])
  | some source => (source.first.map convert, [.int63])

/-- Go 1.27.0, src/math/rand/rand.go:95–116. -/
def randInt63 (src : WordState) : WordResult := pull src BitVec.toNat

def randInt31 (src : WordState) : WordResult :=
  pull src fun x => (x >>> 32).toNat

def randUint32 (src : WordState) : WordResult :=
  pull src fun x => (x >>> 31).toNat

def randInt (width : Nat) (src : WordState) : WordResult :=
  pull src fun x =>
    let u := x.setWidth width
    ((u <<< 1) >>> 1).toNat

def randUint64 (src : WordState) : WordResult :=
  match src with
  | none => (none, [])
  | some source =>
    match source.wide with
    | some wide => (wide.map BitVec.toNat, [.uint64])
    | none =>
      match source.first with
      | none => (none, [.int63])
      | some x =>
        let lower : BitVec 64 := x.setWidth 64 >>> 31
        let result := source.second.map fun y =>
          (BitVec.or lower ((y.setWidth 64).shiftLeft 32)).toNat
        (result, [.int63, .int63])

theorem randInt63_word (x : BitVec 63) (second : Option (BitVec 63))
    (wide : Option (Option (BitVec 64))) :
    randInt63 (some ⟨some x, second, wide⟩) = (some x.toNat, [.int63]) := rfl

theorem randInt31_high (x : BitVec 63) (second : Option (BitVec 63))
    (wide : Option (Option (BitVec 64))) :
    randInt31 (some ⟨some x, second, wide⟩) = (some (x.toNat / 2^32), [.int63]) := by
  simp [randInt31, pull, Nat.shiftRight_eq_div_pow]

theorem randUint32_high (x : BitVec 63) (second : Option (BitVec 63))
    (wide : Option (Option (BitVec 64))) :
    randUint32 (some ⟨some x, second, wide⟩) = (some (x.toNat / 2^31), [.int63]) := by
  simp [randUint32, pull, Nat.shiftRight_eq_div_pow]

private theorem int31Bits (x : BitVec 63) :
    (((x.setWidth 32) <<< 1) >>> 1) = ((x.extractLsb' 0 31).setWidth 32) := by
  apply BitVec.eq_of_getLsbD_eq_iff.mpr
  intro i hi
  have shift : 1 + i - 1 = i := by omega
  have nonzero : ¬ 1 + i < 1 := by omega
  by_cases h : i < 31
  · have within : 1 + i < 32 := by omega
    simp [hi, h, within, nonzero, shift]
  · have within : ¬ 1 + i < 32 := by omega
    simp [hi, h, within, nonzero, shift]

private theorem int63Bits (x : BitVec 63) :
    (((x.setWidth 64) <<< 1) >>> 1) = x.setWidth 64 := by
  apply BitVec.eq_of_getLsbD_eq_iff.mpr
  intro i hi
  have shift : 1 + i - 1 = i := by omega
  have nonzero : ¬ 1 + i < 1 := by omega
  by_cases h : i < 63
  · have within : 1 + i < 64 := by omega
    simp [hi, within, nonzero, shift]
  · have within : ¬ 1 + i < 64 := by omega
    have higher : x.getLsbD i = false := BitVec.getLsbD_of_ge x i (by omega)
    simp [hi, within, higher, nonzero, shift]

theorem randInt_32 (x : BitVec 63) (second : Option (BitVec 63))
    (wide : Option (Option (BitVec 64))) :
    randInt 32 (some ⟨some x, second, wide⟩) = (some (x.toNat % 2^31), [.int63]) := by
  unfold randInt pull
  change (some ((((x.setWidth 32) <<< 1) >>> 1).toNat), [WordCall.int63]) = _
  rw [int31Bits]
  simp [BitVec.toNat_setWidth_of_le (by decide : 31 ≤ 32), BitVec.extractLsb', Nat.shiftRight_eq_div_pow]

theorem randInt_64 (x : BitVec 63) (second : Option (BitVec 63))
    (wide : Option (Option (BitVec 64))) :
    randInt 64 (some ⟨some x, second, wide⟩) = (some x.toNat, [.int63]) := by
  unfold randInt pull
  change (some ((((x.setWidth 64) <<< 1) >>> 1).toNat), [WordCall.int63]) = _
  rw [int63Bits]
  simp [BitVec.toNat_setWidth_of_le (by decide : 63 ≤ 64)]

private theorem fallbackBits (x y : BitVec 63) :
    (BitVec.or ((x.setWidth 64).ushiftRight 31) ((y.setWidth 64).shiftLeft 32)) =
      (y.extractLsb' 0 32) ++ (x.extractLsb' 31 32) := by
  change ((x.setWidth 64 >>> 31) ||| (y.setWidth 64 <<< 32)) = _
  apply BitVec.eq_of_getLsbD_eq_iff.mpr
  intro i hi
  rw [BitVec.getLsbD_append]
  by_cases low : i < 32
  · have within : 31 + i < 64 := by omega
    simp [low, hi, within]
  · have within : i - 32 < 32 := by omega
    have xHigh : x.getLsbD (31 + i) = false := BitVec.getLsbD_of_ge x (31 + i) (by omega)
    simp [low, hi, within, xHigh]

theorem randUint64_fallback (x y : BitVec 63) :
    randUint64 (some ⟨some x, some y, none⟩) =
      (some (((y.extractLsb' 0 32) ++ (x.extractLsb' 31 32)).toNat), [.int63, .int63]) := by
  unfold randUint64
  change (some ((BitVec.or ((x.setWidth 64).ushiftRight 31) ((y.setWidth 64).shiftLeft 32)).toNat), [WordCall.int63, WordCall.int63]) = _
  rw [fallbackBits]

theorem randUint64_wide (first second : Option (BitVec 63)) (word : BitVec 64) :
    randUint64 (some ⟨first, second, some (some word)⟩) = (some word.toNat, [.uint64]) := rfl

theorem randUint64_firstPanics (second : Option (BitVec 63)) :
    randUint64 (some ⟨none, second, none⟩) = (none, [.int63]) := rfl

theorem randUint64_secondPanics (first : BitVec 63) :
    randUint64 (some ⟨some first, none, none⟩) = (none, [.int63, .int63]) := rfl

end GoLean.Math.Rand

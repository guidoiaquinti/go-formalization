import GoLean.Math.Rand.SourceUint64

namespace GoLean.Math.Rand

private def mask63 (word : BitVec 64) : BitVec 64 :=
  word &&& 9223372036854775807#64

/-- Go 1.27.0, src/math/rand/rng.go:233–235. Retain the complete
    Uint64 transition, clearing the top bit of the returned word alone. -/
def rngSourceInt63 (receiver : Option SeededSource) : Option (Int × SeededSource) :=
  (rngSourceUint64 receiver).map fun (word, state) => ((mask63 word).toInt, state)

private theorem mask63_nat (word : BitVec 64) :
    (mask63 word).toNat = word.toNat % 2^63 := by
  rw [mask63, BitVec.toNat_and]
  change word.toNat &&& (2^63 - 1) = _
  exact Nat.and_two_pow_sub_one_eq_mod word.toNat 63

private theorem mask63_signed (word : BitVec 64) :
    (mask63 word).toInt = (word.toNat % 2^63 : Nat) := by
  have bounded := Nat.mod_lt word.toNat (by decide : 0 < 2^63)
  have low : 2 * (mask63 word).toNat < 2^64 := by
    rw [mask63_nat]
    omega
  rw [BitVec.toInt_eq_toNat_of_lt low, mask63_nat]

theorem rngSourceInt63_lowBits (receiver : Option SeededSource) :
    rngSourceInt63 receiver =
      (rngSourceUint64 receiver).map (fun (word, state) => (Int.ofNat (word.toNat % 2^63), state)) := by
  unfold rngSourceInt63
  simp only [mask63_signed]
  rfl

theorem rngSourceInt63_range (receiver : Option SeededSource) (value : Int) (state : SeededSource)
    (returned : rngSourceInt63 receiver = some (value, state)) : 0 ≤ value ∧ value < 2^63 := by
  rw [rngSourceInt63_lowBits] at returned
  cases h : rngSourceUint64 receiver with
  | none => simp [h] at returned
  | some pair =>
    rcases pair with ⟨word, updated⟩
    simp [h] at returned
    obtain ⟨rfl, _⟩ := returned
    have bound := Nat.mod_lt word.toNat (by decide : 0 < 2^63)
    omega

theorem rngSourceInt63_nil : rngSourceInt63 none = none := rfl

end GoLean.Math.Rand

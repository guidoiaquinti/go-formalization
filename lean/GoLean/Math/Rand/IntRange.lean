import GoLean.Math.Rand.Bounded

namespace GoLean.Math.Rand

/-- Go 1.27.0, src/math/rand/rand.go:178–186. Each script word is the
underlying Int63 reply, before the Int31 branch discards the low bits. -/
def randIntn (bound : Int) (words : List Nat) : Option Nat × Nat :=
  if bound ≤ 0 then (none, 0)
  else if bound ≤ 2^31 - 1 then randInt31n bound (words.map (· / 2^32))
  else randInt63n bound words

private def scaledInt31n (bound : Nat) : List Nat → Option Nat × Nat
  | [] => (none, 1)
  | word :: rest =>
    let product := (word / 2^31) * bound
    let low := product % 2^32
    if low < bound ∧ low < 2^32 % bound then
      let (value, pulls) := scaledInt31n bound rest
      (value, pulls + 1)
    else (some (product / 2^32), 1)

/-- Go 1.27.0, src/math/rand/rand.go:161–174, for positive int32 bounds.
A lawful Int63 reply supplies the top 32 bits to Uint32. -/
def randInt31nScaled := scaledInt31n

theorem randIntn_invalid (bound : Int) (words : List Nat) (invalid : bound ≤ 0) :
    randIntn bound words = (none, 0) := by
  simp [randIntn, invalid]

theorem randIntn_narrow (bound : Int) (words : List Nat)
    (positive : 0 < bound) (narrow : bound ≤ 2^31 - 1) :
    randIntn bound words = randInt31n bound (words.map (· / 2^32)) := by
  rw [randIntn, ite_eq_right (Int.not_le.mpr positive), ite_eq_left narrow]

theorem randIntn_wide (bound : Int) (words : List Nat) (wide : 2^31 - 1 < bound) :
    randIntn bound words = randInt63n bound words := by
  have positive : 0 < bound := by omega
  rw [randIntn, ite_eq_right (Int.not_le.mpr positive), ite_eq_right (Int.not_le.mpr wide)]

theorem randInt31nScaled_exhaustion (bound : Nat) :
    randInt31nScaled bound [] = (none, 1) := rfl

theorem randInt31nScaled_rejectZero :
    randInt31nScaled 3 [0, (2^32 - 1) * 2^31] = (some 2, 2) := by decide

theorem randInt31nScaled_range (bound : Nat) (words : List Nat) (value : Nat)
    (positive : 0 < bound) (lawful : ∀ word ∈ words, word < 2^63)
    (returned : (randInt31nScaled bound words).1 = some value) :
    value < bound := by
  induction words with
  | nil => simp [randInt31nScaled, scaledInt31n] at returned
  | cons word rest ih =>
    simp only [randInt31nScaled, scaledInt31n] at returned
    split at returned
    · exact ih (fun next member => lawful next (List.mem_cons_of_mem _ member)) returned
    · simp only [Option.some.injEq] at returned
      rw [← returned, Nat.div_lt_iff_lt_mul (by decide : 0 < 2^32)]
      have wordBound := lawful word (List.mem_cons_self ..)
      have narrow : word / 2^31 < 2^32 := by omega
      simpa [Nat.mul_comm] using Nat.mul_lt_mul_of_pos_right narrow positive

end GoLean.Math.Rand

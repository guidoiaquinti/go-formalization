namespace GoLean.Strconv

/-- Go 1.27.0, src/strconv/quote.go:228–239. The rune result is nonnegative. -/
def unhex (b : UInt8) : Nat × Bool :=
  let c := b.toNat
  if 48 ≤ c ∧ c ≤ 57 then (c - 48, true)
  else if 97 ≤ c ∧ c ≤ 102 then (c - 97 + 10, true)
  else if 65 ≤ c ∧ c ≤ 70 then (c - 65 + 10, true)
  else (0, false)

theorem unhex_spec (b : UInt8) :
    let c := b.toNat
    (unhex b).2 = true ↔
      (48 ≤ c ∧ c ≤ 57) ∨ (65 ≤ c ∧ c ≤ 70) ∨ (97 ≤ c ∧ c ≤ 102) := by
  unfold unhex
  dsimp
  split <;> rename_i h₀
  · simp [h₀]
  split <;> rename_i h₁
  · simp [h₁]
  split <;> rename_i h₂
  · simp [h₂]
  · simp [h₀, h₁, h₂]

theorem unhex_value (b : UInt8) :
    (unhex b).1 =
      if 48 ≤ b.toNat ∧ b.toNat ≤ 57 then b.toNat - 48
      else if 65 ≤ b.toNat ∧ b.toNat ≤ 70 then b.toNat - 55
      else if 97 ≤ b.toNat ∧ b.toNat ≤ 102 then b.toNat - 87
      else 0 := by
  unfold unhex
  dsimp
  split <;> rename_i h₀
  · rfl
  split <;> rename_i h₁
  · have hu : ¬ (65 ≤ b.toNat ∧ b.toNat ≤ 70) := by omega
    simp [hu]
    omega
  split <;> rename_i h₂
  · simp
    omega
  · simp

end GoLean.Strconv

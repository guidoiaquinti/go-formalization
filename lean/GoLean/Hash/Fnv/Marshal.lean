import GoLean.Hash.Fnv.Sum

namespace GoLean.Hash.Fnv.Marshal

private def magic (variant : Nat) : List Nat := [102, 110, 118, variant]

/-- Go 1.27.0 hash/fnv/fnv.go:222. Append the format marker and the accumulator. -/
def append32 (word : BitVec 32) (initial : List Nat) : List Nat × Bool :=
  (Sum.sum32 word (initial ++ magic 1), false)

/-- Go 1.27.0 hash/fnv/fnv.go:228. Marshal by appending to an empty slice. -/
def marshal32 (word : BitVec 32) : List Nat × Bool :=
  append32 word []

theorem append32_frame (word : BitVec 32) (initial : List Nat) :
    (append32 word initial).1.take (initial.length + 4) = initial ++ [102, 110, 118, 1] ∧
    (append32 word initial).1.length = initial.length + 8 ∧
    (append32 word initial).2 = false := by
  have shape := Sum.sum32_shape word (initial ++ magic 1)
  exact ⟨by simpa [append32, magic] using shape.1,
    by simpa [append32, magic, Nat.add_assoc] using shape.2, rfl⟩

theorem marshal32_frame (word : BitVec 32) :
    (marshal32 word).1.take 4 = [102, 110, 118, 1] ∧
    (marshal32 word).1.length = 8 ∧
    (marshal32 word).2 = false := by
  simpa [marshal32] using append32_frame word []

/-- Go 1.27.0 hash/fnv/fnv.go:232. Append the format marker and the accumulator. -/
def append32a (word : BitVec 32) (initial : List Nat) : List Nat × Bool :=
  (Sum.sum32a word (initial ++ magic 2), false)

/-- Go 1.27.0 hash/fnv/fnv.go:238. Marshal by appending to an empty slice. -/
def marshal32a (word : BitVec 32) : List Nat × Bool :=
  append32a word []

theorem append32a_frame (word : BitVec 32) (initial : List Nat) :
    (append32a word initial).1.take (initial.length + 4) = initial ++ [102, 110, 118, 2] ∧
    (append32a word initial).1.length = initial.length + 8 ∧
    (append32a word initial).2 = false := by
  have shape := Sum.sum32a_shape word (initial ++ magic 2)
  exact ⟨by simpa [append32a, magic] using shape.1,
    by simpa [append32a, magic, Nat.add_assoc] using shape.2, rfl⟩

theorem marshal32a_frame (word : BitVec 32) :
    (marshal32a word).1.take 4 = [102, 110, 118, 2] ∧
    (marshal32a word).1.length = 8 ∧
    (marshal32a word).2 = false := by
  simpa [marshal32a] using append32a_frame word []

/-- Go 1.27.0 hash/fnv/fnv.go:242. Append the format marker and the accumulator. -/
def append64 (word : BitVec 64) (initial : List Nat) : List Nat × Bool :=
  (Sum.sum64 word (initial ++ magic 3), false)

/-- Go 1.27.0 hash/fnv/fnv.go:248. Marshal by appending to an empty slice. -/
def marshal64 (word : BitVec 64) : List Nat × Bool :=
  append64 word []

theorem append64_frame (word : BitVec 64) (initial : List Nat) :
    (append64 word initial).1.take (initial.length + 4) = initial ++ [102, 110, 118, 3] ∧
    (append64 word initial).1.length = initial.length + 12 ∧
    (append64 word initial).2 = false := by
  have shape := Sum.sum64_shape word (initial ++ magic 3)
  exact ⟨by simpa [append64, magic] using shape.1,
    by simpa [append64, magic, Nat.add_assoc] using shape.2, rfl⟩

theorem marshal64_frame (word : BitVec 64) :
    (marshal64 word).1.take 4 = [102, 110, 118, 3] ∧
    (marshal64 word).1.length = 12 ∧
    (marshal64 word).2 = false := by
  simpa [marshal64] using append64_frame word []

/-- Go 1.27.0 hash/fnv/fnv.go:252. Append the format marker and the accumulator. -/
def append64a (word : BitVec 64) (initial : List Nat) : List Nat × Bool :=
  (Sum.sum64a word (initial ++ magic 4), false)

/-- Go 1.27.0 hash/fnv/fnv.go:258. Marshal by appending to an empty slice. -/
def marshal64a (word : BitVec 64) : List Nat × Bool :=
  append64a word []

theorem append64a_frame (word : BitVec 64) (initial : List Nat) :
    (append64a word initial).1.take (initial.length + 4) = initial ++ [102, 110, 118, 4] ∧
    (append64a word initial).1.length = initial.length + 12 ∧
    (append64a word initial).2 = false := by
  have shape := Sum.sum64a_shape word (initial ++ magic 4)
  exact ⟨by simpa [append64a, magic] using shape.1,
    by simpa [append64a, magic, Nat.add_assoc] using shape.2, rfl⟩

theorem marshal64a_frame (word : BitVec 64) :
    (marshal64a word).1.take 4 = [102, 110, 118, 4] ∧
    (marshal64a word).1.length = 12 ∧
    (marshal64a word).2 = false := by
  simpa [marshal64a] using append64a_frame word []

/-- Go 1.27.0 hash/fnv/fnv.go:262. Append the format marker and the accumulator. -/
def append128 (high low : BitVec 64) (initial : List Nat) : List Nat × Bool :=
  (Sum.sum128 high low (initial ++ magic 5), false)

/-- Go 1.27.0 hash/fnv/fnv.go:269. Marshal by appending to an empty slice. -/
def marshal128 (high low : BitVec 64) : List Nat × Bool :=
  append128 high low []

theorem append128_frame (high low : BitVec 64) (initial : List Nat) :
    (append128 high low initial).1.take (initial.length + 4) = initial ++ [102, 110, 118, 5] ∧
    (append128 high low initial).1.length = initial.length + 20 ∧
    (append128 high low initial).2 = false := by
  have shape := Sum.sum128_shape high low (initial ++ magic 5)
  exact ⟨by simpa [append128, magic] using shape.1,
    by simpa [append128, magic, Nat.add_assoc] using shape.2, rfl⟩

theorem marshal128_frame (high low : BitVec 64) :
    (marshal128 high low).1.take 4 = [102, 110, 118, 5] ∧
    (marshal128 high low).1.length = 20 ∧
    (marshal128 high low).2 = false := by
  simpa [marshal128] using append128_frame high low []

/-- Go 1.27.0 hash/fnv/fnv.go:273. Append the format marker and the accumulator. -/
def append128a (high low : BitVec 64) (initial : List Nat) : List Nat × Bool :=
  (Sum.sum128a high low (initial ++ magic 6), false)

/-- Go 1.27.0 hash/fnv/fnv.go:280. Marshal by appending to an empty slice. -/
def marshal128a (high low : BitVec 64) : List Nat × Bool :=
  append128a high low []

theorem append128a_frame (high low : BitVec 64) (initial : List Nat) :
    (append128a high low initial).1.take (initial.length + 4) = initial ++ [102, 110, 118, 6] ∧
    (append128a high low initial).1.length = initial.length + 20 ∧
    (append128a high low initial).2 = false := by
  have shape := Sum.sum128a_shape high low (initial ++ magic 6)
  exact ⟨by simpa [append128a, magic] using shape.1,
    by simpa [append128a, magic, Nat.add_assoc] using shape.2, rfl⟩

theorem marshal128a_frame (high low : BitVec 64) :
    (marshal128a high low).1.take 4 = [102, 110, 118, 6] ∧
    (marshal128a high low).1.length = 20 ∧
    (marshal128a high low).2 = false := by
  simpa [marshal128a] using append128a_frame high low []

theorem append32_payload (word : BitVec 32) (initial : List Nat) :
    (append32 word initial).1.drop (initial.length + 4) =
      (List.range 4).map (fun i => (word.toNat / 256 ^ (3 - i)) % 256) := by
  simpa [append32, magic] using Sum.sum32_payload word (initial ++ magic 1)

theorem marshal32_payload (word : BitVec 32) :
    (marshal32 word).1.drop 4 =
      (List.range 4).map (fun i => (word.toNat / 256 ^ (3 - i)) % 256) := by
  simpa [marshal32] using append32_payload word []

theorem append32a_payload (word : BitVec 32) (initial : List Nat) :
    (append32a word initial).1.drop (initial.length + 4) =
      (List.range 4).map (fun i => (word.toNat / 256 ^ (3 - i)) % 256) := by
  simpa [append32a, magic] using Sum.sum32a_payload word (initial ++ magic 2)

theorem marshal32a_payload (word : BitVec 32) :
    (marshal32a word).1.drop 4 =
      (List.range 4).map (fun i => (word.toNat / 256 ^ (3 - i)) % 256) := by
  simpa [marshal32a] using append32a_payload word []

theorem append64_payload (word : BitVec 64) (initial : List Nat) :
    (append64 word initial).1.drop (initial.length + 4) =
      (List.range 8).map (fun i => (word.toNat / 256 ^ (7 - i)) % 256) := by
  simpa [append64, magic] using Sum.sum64_payload word (initial ++ magic 3)

theorem marshal64_payload (word : BitVec 64) :
    (marshal64 word).1.drop 4 =
      (List.range 8).map (fun i => (word.toNat / 256 ^ (7 - i)) % 256) := by
  simpa [marshal64] using append64_payload word []

theorem append64a_payload (word : BitVec 64) (initial : List Nat) :
    (append64a word initial).1.drop (initial.length + 4) =
      (List.range 8).map (fun i => (word.toNat / 256 ^ (7 - i)) % 256) := by
  simpa [append64a, magic] using Sum.sum64a_payload word (initial ++ magic 4)

theorem marshal64a_payload (word : BitVec 64) :
    (marshal64a word).1.drop 4 =
      (List.range 8).map (fun i => (word.toNat / 256 ^ (7 - i)) % 256) := by
  simpa [marshal64a] using append64a_payload word []

theorem append128_payload (high low : BitVec 64) (initial : List Nat) :
    (append128 high low initial).1.drop (initial.length + 4) =
      (List.range 8).map (fun i => (high.toNat / 256 ^ (7 - i)) % 256) ++
      (List.range 8).map (fun i => (low.toNat / 256 ^ (7 - i)) % 256) := by
  simpa [append128, magic] using Sum.sum128_payload high low (initial ++ magic 5)

theorem marshal128_payload (high low : BitVec 64) :
    (marshal128 high low).1.drop 4 =
      (List.range 8).map (fun i => (high.toNat / 256 ^ (7 - i)) % 256) ++
      (List.range 8).map (fun i => (low.toNat / 256 ^ (7 - i)) % 256) := by
  simpa [marshal128] using append128_payload high low []

theorem append128a_payload (high low : BitVec 64) (initial : List Nat) :
    (append128a high low initial).1.drop (initial.length + 4) =
      (List.range 8).map (fun i => (high.toNat / 256 ^ (7 - i)) % 256) ++
      (List.range 8).map (fun i => (low.toNat / 256 ^ (7 - i)) % 256) := by
  simpa [append128a, magic] using Sum.sum128a_payload high low (initial ++ magic 6)

theorem marshal128a_payload (high low : BitVec 64) :
    (marshal128a high low).1.drop 4 =
      (List.range 8).map (fun i => (high.toNat / 256 ^ (7 - i)) % 256) ++
      (List.range 8).map (fun i => (low.toNat / 256 ^ (7 - i)) % 256) := by
  simpa [marshal128a] using append128a_payload high low []

end GoLean.Hash.Fnv.Marshal

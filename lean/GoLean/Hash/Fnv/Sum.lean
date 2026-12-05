namespace GoLean.Hash.Fnv.Sum

private def bigEndian (width word : Nat) : List Nat :=
  (List.range width).map fun index => (word >>> (8 * (width - 1 - index))) % 256

/-- Go 1.27.0 hash/fnv/fnv.go:180–183. Append the accumulator in big-endian order. -/
def sum32 (word : BitVec 32) (initial : List Nat) : List Nat :=
  initial ++ bigEndian 4 word.toNat

theorem sum32_shape (word : BitVec 32) (initial : List Nat) :
    (sum32 word initial).take initial.length = initial ∧
    (sum32 word initial).length = initial.length + 4 := by
  simp [sum32, bigEndian]

/-- Go 1.27.0 hash/fnv/fnv.go:185–188. Append the accumulator in big-endian order. -/
def sum32a (word : BitVec 32) (initial : List Nat) : List Nat :=
  initial ++ bigEndian 4 word.toNat

theorem sum32a_shape (word : BitVec 32) (initial : List Nat) :
    (sum32a word initial).take initial.length = initial ∧
    (sum32a word initial).length = initial.length + 4 := by
  simp [sum32a, bigEndian]

/-- Go 1.27.0 hash/fnv/fnv.go:190–193. Append the accumulator in big-endian order. -/
def sum64 (word : BitVec 64) (initial : List Nat) : List Nat :=
  initial ++ bigEndian 8 word.toNat

theorem sum64_shape (word : BitVec 64) (initial : List Nat) :
    (sum64 word initial).take initial.length = initial ∧
    (sum64 word initial).length = initial.length + 8 := by
  simp [sum64, bigEndian]

/-- Go 1.27.0 hash/fnv/fnv.go:195–198. Append the accumulator in big-endian order. -/
def sum64a (word : BitVec 64) (initial : List Nat) : List Nat :=
  initial ++ bigEndian 8 word.toNat

theorem sum64a_shape (word : BitVec 64) (initial : List Nat) :
    (sum64a word initial).take initial.length = initial ∧
    (sum64a word initial).length = initial.length + 8 := by
  simp [sum64a, bigEndian]

/-- Go 1.27.0 hash/fnv/fnv.go:200–203. Append the accumulator in big-endian order. -/
def sum128 (high low : BitVec 64) (initial : List Nat) : List Nat :=
  (initial ++ bigEndian 8 high.toNat) ++ bigEndian 8 low.toNat

theorem sum128_shape (high low : BitVec 64) (initial : List Nat) :
    (sum128 high low initial).take initial.length = initial ∧
    (sum128 high low initial).length = initial.length + 16 := by
  simp [sum128, List.append_assoc, bigEndian]

/-- Go 1.27.0 hash/fnv/fnv.go:205–208. Append the accumulator in big-endian order. -/
def sum128a (high low : BitVec 64) (initial : List Nat) : List Nat :=
  (initial ++ bigEndian 8 high.toNat) ++ bigEndian 8 low.toNat

theorem sum128a_shape (high low : BitVec 64) (initial : List Nat) :
    (sum128a high low initial).take initial.length = initial ∧
    (sum128a high low initial).length = initial.length + 16 := by
  simp [sum128a, List.append_assoc, bigEndian]

private theorem byteRadixPower (exponent : Nat) :
    2 ^ (8 * exponent) = 256 ^ exponent := by
  rw [Nat.pow_mul]

theorem sum32_payload (word : BitVec 32) (initial : List Nat) :
    (sum32 word initial).drop initial.length =
      (List.range 4).map (fun i => (word.toNat / 256 ^ (3 - i)) % 256) := by
  simp [sum32, bigEndian, Nat.shiftRight_eq_div_pow, byteRadixPower]

theorem sum32a_payload (word : BitVec 32) (initial : List Nat) :
    (sum32a word initial).drop initial.length =
      (List.range 4).map (fun i => (word.toNat / 256 ^ (3 - i)) % 256) := by
  simp [sum32a, bigEndian, Nat.shiftRight_eq_div_pow, byteRadixPower]

theorem sum64_payload (word : BitVec 64) (initial : List Nat) :
    (sum64 word initial).drop initial.length =
      (List.range 8).map (fun i => (word.toNat / 256 ^ (7 - i)) % 256) := by
  simp [sum64, bigEndian, Nat.shiftRight_eq_div_pow, byteRadixPower]

theorem sum64a_payload (word : BitVec 64) (initial : List Nat) :
    (sum64a word initial).drop initial.length =
      (List.range 8).map (fun i => (word.toNat / 256 ^ (7 - i)) % 256) := by
  simp [sum64a, bigEndian, Nat.shiftRight_eq_div_pow, byteRadixPower]

theorem sum128_payload (high low : BitVec 64) (initial : List Nat) :
    (sum128 high low initial).drop initial.length =
      (List.range 8).map (fun i => (high.toNat / 256 ^ (7 - i)) % 256) ++
      (List.range 8).map (fun i => (low.toNat / 256 ^ (7 - i)) % 256) := by
  simp [sum128, bigEndian, List.append_assoc, Nat.shiftRight_eq_div_pow, byteRadixPower]

theorem sum128a_payload (high low : BitVec 64) (initial : List Nat) :
    (sum128a high low initial).drop initial.length =
      (List.range 8).map (fun i => (high.toNat / 256 ^ (7 - i)) % 256) ++
      (List.range 8).map (fun i => (low.toNat / 256 ^ (7 - i)) % 256) := by
  simp [sum128a, bigEndian, List.append_assoc, Nat.shiftRight_eq_div_pow, byteRadixPower]

end GoLean.Hash.Fnv.Sum

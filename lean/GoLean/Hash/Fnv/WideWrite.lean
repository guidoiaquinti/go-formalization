namespace GoLean.Hash.Fnv.WideWrite

private def timesPrime128 (state : BitVec 64 × BitVec 64) : BitVec 64 × BitVec 64 :=
  let product := state.2.toNat * 0x13b
  let carry := BitVec.ofNat 64 (product / 2^64)
  (carry + ((state.2 <<< 24) + 0x13b * state.1), BitVec.ofNat 64 product)

private def xorLow (state : BitVec 64 × BitVec 64) (byte : BitVec 8) :
    BitVec 64 × BitVec 64 :=
  (state.1, state.2 ^^^ byte.zeroExtend 64)

/-- Go 1.27.0 hash/fnv/fnv.go:120–128. -/
def write64 (state : BitVec 64) (data : List (BitVec 8)) : BitVec 64 × Nat × Option Unit :=
  (data.foldl (fun hash byte => (hash * 1099511628211) ^^^ byte.zeroExtend 64) state,
    data.length, none)

/-- Go 1.27.0 hash/fnv/fnv.go:130–138. -/
def write64a (state : BitVec 64) (data : List (BitVec 8)) : BitVec 64 × Nat × Option Unit :=
  (data.foldl (fun hash byte => (hash ^^^ byte.zeroExtend 64) * 1099511628211) state,
    data.length, none)

/-- Go 1.27.0 hash/fnv/fnv.go:140–151. -/
def write128 (state : BitVec 64 × BitVec 64) (data : List (BitVec 8)) : (BitVec 64 × BitVec 64) × Nat × Option Unit :=
  (data.foldl (fun hash byte => xorLow (timesPrime128 hash) byte) state,
    data.length, none)

/-- Go 1.27.0 hash/fnv/fnv.go:153–164. -/
def write128a (state : BitVec 64 × BitVec 64) (data : List (BitVec 8)) : (BitVec 64 × BitVec 64) × Nat × Option Unit :=
  (data.foldl (fun hash byte => timesPrime128 (xorLow hash byte)) state,
    data.length, none)

private theorem timesPrime128_fullWidth (high low : BitVec 64) :
    let result := timesPrime128 (high, low)
    result.1.toNat * 2^64 + result.2.toNat =
      ((high.toNat * 2^64 + low.toNat) * (2^88 + 315)) % 2^128 := by
  simp [timesPrime128, BitVec.toNat_shiftLeft, Nat.shiftLeft_eq]
  omega

theorem write64_step (state : BitVec 64) (byte : BitVec 8) :
    write64 state [byte] = ((state * 0x100000001b3) ^^^ byte.zeroExtend 64, 1, none) := rfl

theorem write64a_step (state : BitVec 64) (byte : BitVec 8) :
    write64a state [byte] = ((state ^^^ byte.zeroExtend 64) * 0x100000001b3, 1, none) := rfl

theorem write128_step (high low : BitVec 64) (byte : BitVec 8) :
    let result := write128 (high, low) [byte]
    result.1.1.toNat * 2^64 + (result.1.2 ^^^ byte.zeroExtend 64).toNat =
      ((high.toNat * 2^64 + low.toNat) * (2^88 + 315)) % 2^128 ∧
    result.2 = (1, none) := by
  change _ ∧ (1, none) = (1, none)
  refine ⟨?_, rfl⟩
  simpa only [write128, List.foldl_cons, List.foldl_nil, xorLow, BitVec.xor_assoc,
    BitVec.xor_self, BitVec.xor_zero] using timesPrime128_fullWidth high low

theorem write128a_step (high low : BitVec 64) (byte : BitVec 8) :
    let result := write128a (high, low) [byte]
    result.1.1.toNat * 2^64 + result.1.2.toNat =
      ((high.toNat * 2^64 + (low ^^^ byte.zeroExtend 64).toNat) * (2^88 + 315)) % 2^128 ∧
    result.2 = (1, none) := by
  exact ⟨timesPrime128_fullWidth high (low ^^^ byte.zeroExtend 64), rfl⟩

theorem write64_append (state : BitVec 64) (left right : List (BitVec 8)) :
    write64 state (left ++ right) =
      ((write64 (write64 state left).1 right).1, left.length + right.length, none) := by
  simp [write64, List.foldl_append]

theorem write64a_append (state : BitVec 64) (left right : List (BitVec 8)) :
    write64a state (left ++ right) =
      ((write64a (write64a state left).1 right).1, left.length + right.length, none) := by
  simp [write64a, List.foldl_append]

theorem write128_append (state : BitVec 64 × BitVec 64) (left right : List (BitVec 8)) :
    write128 state (left ++ right) =
      ((write128 (write128 state left).1 right).1, left.length + right.length, none) := by
  simp [write128, List.foldl_append]

theorem write128a_append (state : BitVec 64 × BitVec 64) (left right : List (BitVec 8)) :
    write128a state (left ++ right) =
      ((write128a (write128a state left).1 right).1, left.length + right.length, none) := by
  simp [write128a, List.foldl_append]

end GoLean.Hash.Fnv.WideWrite

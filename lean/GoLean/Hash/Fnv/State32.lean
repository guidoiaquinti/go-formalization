import GoLean.Reflect.FNV1

namespace GoLean.Hash.Fnv

/-- Go 1.27.0 hash/fnv/fnv.go:44–47. Project the fresh FNV-1 accumulator. -/
def new32 : BitVec 32 := 0x811c9dc5

/-- Go 1.27.0 hash/fnv/fnv.go:51–54. Project the fresh FNV-1a accumulator. -/
def new32a : BitVec 32 := 0x811c9dc5

/-- Go 1.27.0 hash/fnv/fnv.go:95. -/
def sum32 (state : BitVec 32) : BitVec 32 := state

/-- Go 1.27.0 hash/fnv/fnv.go:96. -/
def sum32a (state : BitVec 32) : BitVec 32 := state

private def fnv1a (state : BitVec 32) (bytes : List (BitVec 8)) : BitVec 32 :=
  bytes.foldl (fun hash byte => (hash ^^^ byte.zeroExtend 32) * 0x01000193) state

/-- Go 1.27.0 hash/fnv/fnv.go:100–108. Consume each byte with multiply then XOR. -/
def write32 (state : BitVec 32) (bytes : List (BitVec 8)) : BitVec 32 × Nat × Option Unit :=
  (GoLean.Reflect.FNV1.fnv1 state bytes, bytes.length, none)

/-- Go 1.27.0 hash/fnv/fnv.go:110–118. Consume each byte with XOR then multiply. -/
def write32a (state : BitVec 32) (bytes : List (BitVec 8)) : BitVec 32 × Nat × Option Unit :=
  (fnv1a state bytes, bytes.length, none)

theorem new32_offset : new32 = 2166136261 := rfl
theorem new32a_offset : new32a = 2166136261 := rfl

theorem sum32_state (state : BitVec 32) : sum32 state = state := rfl
theorem sum32a_state (state : BitVec 32) : sum32a state = state := rfl

theorem write32_empty (state : BitVec 32) : write32 state [] = (state, 0, none) := rfl
theorem write32a_empty (state : BitVec 32) : write32a state [] = (state, 0, none) := rfl

theorem write32_step (state : BitVec 32) (byte : BitVec 8) :
    write32 state [byte] = ((state * 0x01000193) ^^^ byte.zeroExtend 32, 1, none) := rfl

theorem write32a_step (state : BitVec 32) (byte : BitVec 8) :
    write32a state [byte] = ((state ^^^ byte.zeroExtend 32) * 0x01000193, 1, none) := rfl

theorem write32_append (state : BitVec 32) (left right : List (BitVec 8)) :
    write32 state (left ++ right) =
      ((write32 (write32 state left).1 right).1, left.length + right.length, none) := by
  simp [write32, GoLean.Reflect.FNV1.fnv1_append]

theorem write32a_append (state : BitVec 32) (left right : List (BitVec 8)) :
    write32a state (left ++ right) =
      ((write32a (write32a state left).1 right).1, left.length + right.length, none) := by
  simp [write32a, fnv1a, List.foldl_append]

end GoLean.Hash.Fnv

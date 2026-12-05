namespace GoLean.Hash.Fnv.Reset

/-- Go 1.27.0 hash/fnv/fnv.go:88. Model the accumulator after a non-nil Reset.
-/
def reset32 (_ : BitVec 32) : BitVec 32 := 0x811c9dc5

theorem reset32_offset (state : BitVec 32) :
    (reset32 state).toNat = 2166136261 := rfl

/-- Go 1.27.0 hash/fnv/fnv.go:89. Model the accumulator after a non-nil Reset.
-/
def reset32a (_ : BitVec 32) : BitVec 32 := 0x811c9dc5

theorem reset32a_offset (state : BitVec 32) :
    (reset32a state).toNat = 2166136261 := rfl

/-- Go 1.27.0 hash/fnv/fnv.go:90. Model the accumulator after a non-nil Reset.
-/
def reset64 (_ : BitVec 64) : BitVec 64 := 0xcbf29ce484222325

theorem reset64_offset (state : BitVec 64) :
    (reset64 state).toNat = 14695981039346656037 := rfl

/-- Go 1.27.0 hash/fnv/fnv.go:91. Model the accumulator after a non-nil Reset.
-/
def reset64a (_ : BitVec 64) : BitVec 64 := 0xcbf29ce484222325

theorem reset64a_offset (state : BitVec 64) :
    (reset64a state).toNat = 14695981039346656037 := rfl

/-- Go 1.27.0 hash/fnv/fnv.go:92. Model the accumulator after a non-nil Reset.
For 128-bit variants, the high array word occupies the high bits. -/
def reset128 (_ : BitVec 128) : BitVec 128 := 0x6c62272e07bb014262b821756295c58d

theorem reset128_offset (state : BitVec 128) :
    (reset128 state).toNat = 144066263297769815596495629667062367629 := rfl

/-- Go 1.27.0 hash/fnv/fnv.go:93. Model the accumulator after a non-nil Reset.
For 128-bit variants, the high array word occupies the high bits. -/
def reset128a (_ : BitVec 128) : BitVec 128 := 0x6c62272e07bb014262b821756295c58d

theorem reset128a_offset (state : BitVec 128) :
    (reset128a state).toNat = 144066263297769815596495629667062367629 := rfl

end GoLean.Hash.Fnv.Reset

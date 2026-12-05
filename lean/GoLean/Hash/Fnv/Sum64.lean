namespace GoLean.Hash.Fnv.Sum64

/-- Go 1.27.0 hash/fnv/fnv.go:97. Read the non-nil FNV-1 accumulator. -/
def sum64 (state : BitVec 64) : BitVec 64 := state

/-- Go 1.27.0 hash/fnv/fnv.go:98. Read the non-nil FNV-1a accumulator. -/
def sum64a (state : BitVec 64) : BitVec 64 := state

theorem sum64_state (state : BitVec 64) : sum64 state = state := rfl
theorem sum64a_state (state : BitVec 64) : sum64a state = state := rfl

end GoLean.Hash.Fnv.Sum64

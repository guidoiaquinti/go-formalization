namespace GoLean.Hash.Fnv.Clone

/-- Go 1.27.0 hash/fnv/fnv.go:352–355. Copy the non-nil accumulator and return no error. -/
def clone32 (state : BitVec 32) : BitVec 32 × BitVec 32 × Bool :=
  (state, state, false)

theorem clone32_state (state : BitVec 32) :
    clone32 state = (state, state, false) := rfl

/-- Go 1.27.0 hash/fnv/fnv.go:357–360. Copy the non-nil accumulator and return no error. -/
def clone32a (state : BitVec 32) : BitVec 32 × BitVec 32 × Bool :=
  (state, state, false)

theorem clone32a_state (state : BitVec 32) :
    clone32a state = (state, state, false) := rfl

/-- Go 1.27.0 hash/fnv/fnv.go:362–365. Copy the non-nil accumulator and return no error. -/
def clone64 (state : BitVec 64) : BitVec 64 × BitVec 64 × Bool :=
  (state, state, false)

theorem clone64_state (state : BitVec 64) :
    clone64 state = (state, state, false) := rfl

/-- Go 1.27.0 hash/fnv/fnv.go:367–370. Copy the non-nil accumulator and return no error. -/
def clone64a (state : BitVec 64) : BitVec 64 × BitVec 64 × Bool :=
  (state, state, false)

theorem clone64a_state (state : BitVec 64) :
    clone64a state = (state, state, false) := rfl

/-- Go 1.27.0 hash/fnv/fnv.go:372–375. Copy the non-nil accumulator and return no error. -/
def clone128 (state : BitVec 128) : BitVec 128 × BitVec 128 × Bool :=
  (state, state, false)

theorem clone128_state (state : BitVec 128) :
    clone128 state = (state, state, false) := rfl

/-- Go 1.27.0 hash/fnv/fnv.go:377–380. Copy the non-nil accumulator and return no error. -/
def clone128a (state : BitVec 128) : BitVec 128 × BitVec 128 × Bool :=
  (state, state, false)

theorem clone128a_state (state : BitVec 128) :
    clone128a state = (state, state, false) := rfl

end GoLean.Hash.Fnv.Clone

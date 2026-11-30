namespace GoLean.Crypto.Sha3

/-- Observable metadata of the SHAKE digest. -/
structure Metadata where
  outputLen : Nat
  rate : Nat

-- https://github.com/golang/go/blob/go1.27.0/src/crypto/internal/fips140/sha3/shake.go#L61-L62
-- https://github.com/golang/go/blob/go1.27.0/src/crypto/internal/fips140/sha3/sha3.go#L55-L59
def shakeInternalSize (state : Metadata) : Nat := state.outputLen
def shakeInternalBlockSize (state : Metadata) : Nat := state.rate

-- https://github.com/golang/go/blob/go1.27.0/src/crypto/sha3/sha3.go#L193-L211
-- https://github.com/golang/go/blob/go1.27.0/src/crypto/internal/fips140/sha3/shake.go#L61-L62
-- https://github.com/golang/go/blob/go1.27.0/src/crypto/internal/fips140/sha3/shake.go#L119-L127
def shakeInit (state : Metadata) : Metadata :=
  if shakeInternalSize state == 0 then ⟨64, 136⟩ else state

-- https://github.com/golang/go/blob/go1.27.0/src/crypto/sha3/sha3.go#L253-L257
def shakeBlockSize (state : Metadata) : Nat × Metadata :=
  let state := shakeInit state
  (shakeInternalBlockSize state, state)

theorem shakeInit_initialized (state : Metadata) (h : state.outputLen ≠ 0) :
    shakeInit state = state := by
  simp [shakeInit, shakeInternalSize, h]

theorem shakeBlockSize_zero : shakeBlockSize ⟨0, 0⟩ = (136, ⟨64, 136⟩) := rfl

theorem shakeBlockSize_initialized (state : Metadata) (h : state.outputLen ≠ 0) :
    shakeBlockSize state = (state.rate, state) := by
  simp [shakeBlockSize, shakeInternalBlockSize, shakeInit_initialized state h]

theorem shakeInternalSize_eq (state : Metadata) :
    shakeInternalSize state = state.outputLen := rfl

theorem shakeInternalBlockSize_eq (state : Metadata) :
    shakeInternalBlockSize state = state.rate := rfl

end GoLean.Crypto.Sha3

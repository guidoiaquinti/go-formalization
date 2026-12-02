import GoLean.Crypto.Internal.Fips140Deps.ByteOrder

namespace GoLean.Crypto.Internal.Fips140.Aes.Gcm

open GoLean.Crypto.Internal.Fips140Deps.ByteOrder (beUint32 beUint64)

structure NonceMaskState where
  ready : Bool
  noncePrefix : Nat
  mask : Nat
  next : Nat

/-- Go 1.27.0 crypto/internal/fips140/aes/gcm/gcm_nonces.go:229–240.
The result reports the new state on success. Failure cases perform no writes. -/
def setNoncePrefixAndMask (receiver : Option NonceMaskState) (nonce : List (BitVec 8)) :
    Except String NonceMaskState :=
  if nonce.length ≠ 12 then .error "length"
  else match receiver with
  | none => .error "nil"
  | some state =>
    if state.ready then .error "ready"
    else .ok { state with
      ready := true
      noncePrefix := (beUint32 (nonce.take 4)).getD 0
      mask := (beUint64 (nonce.drop 4)).getD 0 }

theorem setNoncePrefixAndMask_length (receiver : Option NonceMaskState)
    (nonce : List (BitVec 8)) (invalid : nonce.length ≠ 12) :
    setNoncePrefixAndMask receiver nonce = .error "length" := by
  simp [setNoncePrefixAndMask, invalid]

theorem setNoncePrefixAndMask_nil (nonce : List (BitVec 8)) (valid : nonce.length = 12) :
    setNoncePrefixAndMask none nonce = .error "nil" := by
  simp [setNoncePrefixAndMask, valid]

theorem setNoncePrefixAndMask_ready (state : NonceMaskState) (nonce : List (BitVec 8))
    (valid : nonce.length = 12) (ready : state.ready = true) :
    setNoncePrefixAndMask (some state) nonce = .error "ready" := by
  simp [setNoncePrefixAndMask, valid, ready]

theorem setNoncePrefixAndMask_update (state : NonceMaskState) (nonce : List (BitVec 8))
    (valid : nonce.length = 12) (unready : state.ready = false) :
    setNoncePrefixAndMask (some state) nonce =
      .ok ⟨true, (beUint32 nonce).getD 0, (beUint64 (nonce.drop 4)).getD 0, state.next⟩ := by
  simp [setNoncePrefixAndMask, valid, unready,
    GoLean.Crypto.Internal.Fips140Deps.ByteOrder.beUint32_prefix nonce]

end GoLean.Crypto.Internal.Fips140.Aes.Gcm

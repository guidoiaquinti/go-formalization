import GoLean.Crypto.Internal.Fips140.Aes.Gcm.NewGCMForSSH

namespace GoLean.Crypto.Internal.Fips140.Aes.Gcm

open GoLean.Crypto.Internal.Fips140Deps.ByteOrder (beUint32 beUint64)

/-- Go 1.27.0 crypto/internal/fips140/aes/gcm/gcm_nonces.go:200–210. -/
def newGCMForQUIC (cipher : Option Nat) (iv : List (BitVec 8)) :
    Except String ((Nat × Int × Int) × NonceMaskState) :=
  match newGCMWithXORCounterNonce cipher with
  | .error outcome => .error outcome
  | .ok (core, initial) => (setNoncePrefixAndMask (some initial) iv).map (core, ·)

theorem newGCMForQUIC_nil (iv : List (BitVec 8)) :
    newGCMForQUIC none iv = .error "nil" := rfl

theorem newGCMForQUIC_length (block : Nat) (iv : List (BitVec 8)) (invalid : iv.length ≠ 12) :
    newGCMForQUIC (some block) iv = .error "length" := by
  unfold newGCMForQUIC
  rw [newGCMWithXORCounterNonce_initialized]
  change (setNoncePrefixAndMask (some ⟨false, 0, 0, 0⟩) iv).map ((block, 12, 16), ·) = _
  rw [setNoncePrefixAndMask_length _ _ invalid]
  rfl

theorem newGCMForQUIC_initialized (block : Nat) (iv : List (BitVec 8)) (valid : iv.length = 12) :
    newGCMForQUIC (some block) iv =
      .ok ((block, 12, 16), ⟨true, (beUint32 iv).getD 0, (beUint64 (iv.drop 4)).getD 0, 0⟩) := by
  unfold newGCMForQUIC
  rw [newGCMWithXORCounterNonce_initialized]
  change (setNoncePrefixAndMask (some ⟨false, 0, 0, 0⟩) iv).map ((block, 12, 16), ·) = _
  rw [setNoncePrefixAndMask_update ⟨false, 0, 0, 0⟩ iv valid rfl]
  rfl

end GoLean.Crypto.Internal.Fips140.Aes.Gcm

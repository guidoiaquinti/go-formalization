import GoLean.Crypto.Sha1.New

namespace GoLean.Crypto.Sha1

/-- Go 1.27.0 crypto/sha1/sha1.go:20–22 installs New at crypto.SHA1 (3).
A populated slot represents a constructor by the state of a fresh digest
with BoringCrypto disabled. -/
def registerSha1 (prior : Nat → Option DigestResetState) (slot : Nat) :
    Option DigestResetState :=
  if slot = 3 then some sha1New else prior slot

theorem registerSha1_selected (prior : Nat → Option DigestResetState) :
    registerSha1 prior 3 = some sha1New := rfl

theorem registerSha1_other (prior : Nat → Option DigestResetState) (slot : Nat)
    (other : slot ≠ 3) : registerSha1 prior slot = prior slot := by
  simp [registerSha1, other]

end GoLean.Crypto.Sha1

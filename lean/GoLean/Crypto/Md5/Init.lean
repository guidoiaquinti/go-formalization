import GoLean.Crypto.Md5.New

namespace GoLean.Crypto.Md5

/-- Go 1.27.0 crypto/md5/md5.go:21–23 installs New at crypto.MD5 (2).
A populated slot represents a constructor by the state of a fresh digest. -/
def registerMd5 (prior : Nat → Option DigestResetState) (slot : Nat) :
    Option DigestResetState :=
  if slot = 2 then some md5New else prior slot

theorem registerMd5_selected (prior : Nat → Option DigestResetState) :
    registerMd5 prior 2 = some md5New := rfl

theorem registerMd5_other (prior : Nat → Option DigestResetState) (slot : Nat)
    (other : slot ≠ 2) : registerMd5 prior slot = prior slot := by
  simp [registerMd5, other]

end GoLean.Crypto.Md5

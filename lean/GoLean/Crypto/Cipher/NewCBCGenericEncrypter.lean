import GoLean.Crypto.Cipher.NewCBC

namespace GoLean.Crypto.Cipher

inductive CBCEncrypterInitFailure where
  | validationPanic
  | invalidIV
  | constructor (cause : CBCInitFailure)

/-- Go 1.27.0 crypto/cipher/cbc.go:70–75. Validation calls BlockSize before
the two constructor calls. The IV snapshot is taken between those two. -/
def newCBCGenericEncrypter (validation cached scratch : Option Int)
    (iv : Option (List (BitVec 8))) : Except CBCEncrypterInitFailure CBCInit × Nat :=
  match validation with
  | none => (.error .validationPanic, 1)
  | some size =>
    if size ≠ (iv.getD []).length then (.error .invalidIV, 1)
    else
      let (result, calls) := newCBC cached scratch iv
      let result := match result with
        | .ok state => .ok state
        | .error cause => .error (.constructor cause)
      (result, calls + 1)

theorem newCBCGenericEncrypter_mismatch (size : Int) (cached scratch : Option Int)
    (iv : Option (List (BitVec 8))) (mismatch : size ≠ (iv.getD []).length) :
    newCBCGenericEncrypter (some size) cached scratch iv = (.error .invalidIV, 1) := by
  simp [newCBCGenericEncrypter, mismatch]

theorem newCBCGenericEncrypter_valid (iv : Option (List (BitVec 8))) (cached scratch : Int)
    (nonnegative : ¬ scratch < 0) :
    newCBCGenericEncrypter (some (iv.getD []).length) (some cached) (some scratch) iv =
      (.ok ⟨cached, iv, List.replicate scratch.toNat 0⟩, 3) := by
  simp [newCBCGenericEncrypter, newCBC, nonnegative]

end GoLean.Crypto.Cipher

import GoLean.Crypto.Cipher.NewCBCGenericEncrypter

namespace GoLean.Crypto.Cipher

/-- Go 1.27.0 crypto/cipher/cbc.go:149–154. The generic decrypter uses
the same validation and state initialization. The failure value represents
the mismatch category, with receiver-specific panic text checked in Go. -/
def newCBCGenericDecrypter := newCBCGenericEncrypter

theorem newCBCGenericDecrypter_mismatch (size : Int) (cached scratch : Option Int)
    (iv : Option (List (BitVec 8))) (mismatch : size ≠ (iv.getD []).length) :
    newCBCGenericDecrypter (some size) cached scratch iv = (.error .invalidIV, 1) :=
  newCBCGenericEncrypter_mismatch size cached scratch iv mismatch

theorem newCBCGenericDecrypter_valid (iv : Option (List (BitVec 8))) (cached scratch : Int)
    (nonnegative : ¬ scratch < 0) :
    newCBCGenericDecrypter (some (iv.getD []).length) (some cached) (some scratch) iv =
      (.ok ⟨cached, iv, List.replicate scratch.toNat 0⟩, 3) :=
  newCBCGenericEncrypter_valid iv cached scratch nonnegative

end GoLean.Crypto.Cipher

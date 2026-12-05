import GoLean.Crypto.Cipher.GcmCounterCryptGeneric

namespace GoLean.Crypto.Internal.Fips140.Aes.Gcm

/-- Go 1.27.0 crypto/internal/fips140/aes/gcm/gcm_generic.go:69–87.
The internal AES encryption primitive supplies the mask callback.
The remaining counter loop has the same semantics as crypto/cipher. -/
def counterCryptGeneric := GoLean.Crypto.Cipher.gcmCounterCryptGeneric

theorem counterCryptGeneric_empty (encrypt : List (BitVec 8) → List (BitVec 8))
    (out counter : List (BitVec 8)) :
    counterCryptGeneric encrypt out [] counter = ⟨false, out, counter⟩ := rfl

theorem counterCryptGeneric_shortFirst (encrypt : List (BitVec 8) → List (BitVec 8))
    (out counter : List (BitVec 8)) (b : BitVec 8) (bs : List (BitVec 8))
    (short : out.length < ((b :: bs).take 16).length) :
    counterCryptGeneric encrypt out (b :: bs) counter =
      ⟨true, out, GoLean.Crypto.Cipher.gcmInc32 counter⟩ :=
  GoLean.Crypto.Cipher.gcmCounterCryptGeneric_shortFirst encrypt out counter b bs short

end GoLean.Crypto.Internal.Fips140.Aes.Gcm
